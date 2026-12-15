package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestClientConfiguration(t *testing.T) {
	for _, key := range []string{"", " ", "example key", "example\rkey", "example\nkey", "example\x00key", "example\tkey", "example\u00a0key", "example\x7fkey"} {
		if _, err := New(key); !errors.Is(err, ErrInvalidAPIKey) {
			t.Fatalf("invalid key %q gave %v", key, err)
		}
	}
	for _, base := range []string{"https://user@example.test", "https://example.test?test", "https://example.test?", "https://example.test#", "https://example.test/#test", "ftp://example.test", "file:/example", "https:///path", "https://", "https://example.test/a\tb", "https://example.test/%00"} {
		if _, err := New("example-key", WithBaseURL(base)); !errors.Is(err, ErrInvalidBaseURL) {
			t.Fatalf("invalid URL %q gave %v", base, err)
		}
	}
	t.Setenv("RESEND_API_KEY", "example-key")
	t.Setenv("RESEND_BASE_URL", "example.test/api")
	c, err := NewFromEnv()
	if err != nil || c.Usage.t.baseURL != "https://example.test/api/" {
		t.Fatalf("environment defaults: %v", err)
	}
	if c.Usage.t.httpClient.Timeout != 30*time.Second {
		t.Fatal("unexpected default timeout")
	}
	t.Setenv("RESEND_BASE_URL", "ftp://example.test")
	c, err = NewFromEnv(WithBaseURL("http://example.test/"), WithUserAgent("example/1.0"))
	if err != nil || c.Usage.t.baseURL != "http://example.test/" || c.Usage.t.userAgent != "example/1.0" {
		t.Fatalf("overrides: %v", err)
	}
	c, err = New("example-key")
	if err != nil || c.Usage.t.baseURL != DefaultBaseURL {
		t.Fatalf("default base URL: %v", err)
	}
	for _, option := range []Option{nil, WithHTTPClient(nil), WithUserAgent("example\r\nagent"), WithMaxAttachmentBytes(0), WithMaxResponseBytes(-1)} {
		if _, err := New("example-key", option); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("invalid option gave %v", err)
		}
	}
}

func TestRedirectAndResponseLimit(t *testing.T) {
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("followed redirect to destination")
	}))
	defer destination.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/usage":
			http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
		case "/emails/exact":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{}")
		case "/emails/large":
			_, _ = io.WriteString(w, "{} ")
		}
	}))
	defer server.Close()
	c, err := New("example-key", WithBaseURL(server.URL), WithMaxResponseBytes(2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Usage.Get(t.Context()); !errors.Is(err, ErrRedirectNotAllowed) || !errors.Is(err, ErrTransport) {
		t.Fatalf("redirect: %v", err)
	}
	if _, err := c.Emails.Get(t.Context(), "exact"); err != nil {
		t.Fatalf("exactly at size limit: %v", err)
	}
	if _, err := c.Emails.Get(t.Context(), "large"); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("size limit: %v", err)
	}
}

type failingTransport struct{ err error }

func (t failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, t.err
}

func TestCredentialRedaction(t *testing.T) {
	const key = "example-auth-value"
	const token = "example-issued-token"
	const secret = "whsec_ZXhhbXBsZS1zaWduaW5n"
	hc := &http.Client{Transport: failingTransport{fmt.Errorf("example failure with %s: %w", key, context.DeadlineExceeded)}}
	c, err := New(key, WithHTTPClient(hc))
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewWebhookVerifier(secret)
	if err != nil {
		t.Fatal(err)
	}
	var k APIKey
	if err := json.Unmarshal([]byte(`{"id":"sample","token":"`+token+`"}`), &k); err != nil || k.Token() != token {
		t.Fatalf("API key token: %v", err)
	}
	var webhook Webhook
	if err := json.Unmarshal([]byte(`{"id":"sample","signing_secret":"`+secret+`"}`), &webhook); err != nil || webhook.SigningSecret() != secret {
		t.Fatalf("webhook secret: %v", err)
	}
	for _, value := range []any{k, &k, *c, c, *v, v, webhook, &webhook} {
		var log bytes.Buffer
		slog.New(slog.NewJSONHandler(&log, nil)).Info("example", "value", value)
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		for _, output := range []string{
			fmt.Sprintf("%v %+v %#v %s %q %x", value, value, value, value, value, value),
			log.String(), string(encoded),
		} {
			assertScrubbed(t, output, key, token, secret, "example-signing")
		}
		if !strings.Contains(log.String(), redacted) {
			t.Fatal("structured log lacks redaction")
		}
	}
	text, _ := k.MarshalText()
	jsonValue, _ := k.MarshalJSON()
	if string(text) != redacted || string(jsonValue) != `"[REDACTED]"` {
		t.Fatal("API key marshal methods did not redact")
	}
	_, err = c.Usage.Get(t.Context())
	var transport *TransportError
	if !errors.As(err, &transport) || !errors.Is(err, ErrTransport) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("transport cause: %v", err)
	}
	assertScrubbed(t, fmt.Sprintf("%v %#v %#v", err, transport, transport.Unwrap()), key)
}

func assertScrubbed(t *testing.T, output string, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		if strings.Contains(output, secret) {
			t.Fatal("credential was disclosed")
		}
	}
}

func TestHTTPErrorResponses(t *testing.T) {
	const key = "example-api-key"
	cases := []struct {
		name, body, contentType string
		want                    error
		code                    int
		kind, message           string
	}{
		{"legacy", `{"error":{"code":410,"type":"example-api-key","message":"example-api-key"}}`, "application/json", ErrAPI, 410, redacted, redacted},
		{"string", `{"error":"example-api-key"}`, "application/json", ErrAPI, 422, "Unprocessable Entity", redacted},
		{"charset", `{"statusCode":400,"name":"invalid_parameter","message":"example-api-key"}`, "application/json; charset=utf-8", ErrAPI, 400, "invalid_parameter", redacted},
		{"non-json", strings.Repeat("x", 198) + key + strings.Repeat("x", 300), "text/plain", ErrUnserializableResponse, 0, "", ""},
		{"invalid-json", `{"message":"example-api-key"`, "application/json", ErrUnserializableResponse, 0, "", ""},
		{"empty-json", "", "application/json", ErrUnserializableResponse, 0, "", ""},
		{"problem-json", `{"message":"Rejected"}`, "application/problem+json", ErrAPI, 422, "Unprocessable Entity", "Rejected"},
		{"unknown-name", `{"name":"new_error"}`, "application/json", ErrAPI, 422, "new_error", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(422)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			c, err := New(key, WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Usage.Get(t.Context())
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			assertScrubbed(t, fmt.Sprintf("%v %#v", err, err), key)
			var api *APIError
			if errors.As(err, &api) && (api.HTTPStatus != 422 || api.StatusCode != tc.code || api.Name != tc.kind || api.Message != tc.message) {
				t.Errorf("unexpected API error: %+v", api)
			}
			var unreadable *UnserializableResponseError
			if errors.As(err, &unreadable) && (len(unreadable.BodySnippet) > 200 || unreadable.StatusCode != 422 || unreadable.ContentType != tc.contentType) {
				t.Errorf("unexpected response diagnostic: %+v", unreadable)
			}
		})
	}
}

func TestKnownAPIErrorNames(t *testing.T) {
	names := strings.Fields("application_error concurrent_idempotent_requests daily_quota_exceeded internal_server_error invalid_access invalid_api_key invalid_attachment invalid_from_address invalid_idempotency_key invalid_idempotent_request invalid_parameter invalid_region method_not_allowed missing_api_key missing_required_field monthly_quota_exceeded not_found rate_limit_exceeded restricted_api_key security_error validation_error")
	for _, name := range names {
		body := fmt.Appendf(nil, `{"statusCode":429,"name":%q,"message":"example"}`, name)
		var api *APIError
		err := parseResponse(400, "application/json", body, "", false)
		if !errors.As(err, &api) || api.Name != name || api.StatusCode != 429 || api.HTTPStatus != 400 {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCredentialResponseDiagnostics(t *testing.T) {
	const credential = "example-issued-credential"
	for _, tc := range []struct {
		name, path, contentType, body string
		call                          func(*Client) error
	}{
		{"key content type", "/api-keys", "text/plain", `{"token":"` + credential + `"}`, func(c *Client) error {
			_, err := c.APIKeys.Create(t.Context(), Resource{})
			return err
		}},
		{"key malformed", "/api-keys", "application/json", `{"token":"` + credential + `"`, func(c *Client) error {
			_, err := c.APIKeys.Create(t.Context(), Resource{})
			return err
		}},
		{"key decode", "/api-keys", "application/json", `{"token":"` + credential + `","id":[]}`, func(c *Client) error {
			_, err := c.APIKeys.Create(t.Context(), Resource{})
			return err
		}},
		{"webhook content type", "/webhooks", "text/plain", `{"signing_secret":"` + credential + `"}`, func(c *Client) error {
			_, err := c.Webhooks.Create(t.Context(), Resource{})
			return err
		}},
		{"webhook decode", "/webhooks", "application/json", `{"signing_secret":"` + credential + `","id":[]}`, func(c *Client) error {
			_, err := c.Webhooks.Create(t.Context(), Resource{})
			return err
		}},
		{"webhook rotation content type", "/webhooks/wh_1/signing-secret/rotate", "text/plain", `{"signing_secret":"` + credential + `"}`, func(c *Client) error {
			_, err := c.Webhooks.RotateSigningSecret(t.Context(), "wh_1")
			return err
		}},
		{"webhook rotation decode", "/webhooks/wh_1/signing-secret/rotate", "application/json", `{"signing_secret":"` + credential + `","id":[]}`, func(c *Client) error {
			_, err := c.Webhooks.RotateSigningSecret(t.Context(), "wh_1")
			return err
		}},
		{"credential model on another route", "/other", "application/json", `{"data":[{"token":"` + credential + `","id":[]}]}`, func(c *Client) error {
			_, err := request[Collection[*APIKey]](t.Context(), c.Usage.t, http.MethodGet, route("other"), nil, nil, RequestOptions{})
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path {
					t.Errorf("path = %q, want %q", r.URL.Path, tc.path)
				}
				w.Header().Set("Content-Type", tc.contentType)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			c, err := New("example-key", WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			var unreadable *UnserializableResponseError
			err = tc.call(c)
			if !errors.As(err, &unreadable) || unreadable.BodySnippet != "" {
				t.Fatal("expected an unreadable response error with no body snippet")
			}
			assertScrubbed(t, err.Error(), credential)
		})
	}
}

func TestTransportErrorsOmitURLs(t *testing.T) {
	const endpoint = "inboxes/inbox%40example.test?cursor=private-query"
	const location = "https://redirect.example.test/private-location"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	check := func(t *testing.T, client *Client, want error) {
		t.Helper()
		_, err := request[Resource](t.Context(), client.Usage.t, http.MethodGet, route("inboxes/%s", "inbox@example.test"),
			url.Values{"cursor": {"private-query"}}, nil, RequestOptions{})
		if !errors.Is(err, ErrTransport) || !errors.Is(err, want) {
			t.Fatalf("transport error classification: %v", err)
		}
		assertScrubbed(t, err.Error(), server.URL, endpoint, "inbox%40example.test", "inbox@example.test", "private-query", location, "private-location")
	}

	c, err := New("example-key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	check(t, c, ErrRedirectNotAllowed)

	for _, cause := range []error{context.DeadlineExceeded, context.Canceled, syscall.ECONNREFUSED} {
		c, err := New("example-key", WithBaseURL(server.URL), WithHTTPClient(&http.Client{
			Transport: failingTransport{&url.Error{
				Op: "nested", URL: server.URL + "/" + endpoint,
				Err: fmt.Errorf("exchange at %s/inboxes/inbox@example.test?cursor=private-query: %w", server.URL, cause),
			}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		check(t, c, cause)
	}
}

func TestNonSuccessHTTPStatus(t *testing.T) {
	for _, status := range []int{199, 300, 304, 400, 503} {
		err := parseResponse(status, "application/json", []byte(`{}`), "", false)
		if status < 400 {
			if !errors.Is(err, ErrUnserializableResponse) {
				t.Errorf("HTTP %d: %v", status, err)
			}
			continue
		}
		var api *APIError
		if !errors.As(err, &api) || api.HTTPStatus != status || api.StatusCode != status || api.Name != http.StatusText(status) {
			t.Errorf("HTTP %d: %v", status, err)
		}
	}
}

func TestCredentialEndpointsOmitStructuredAPIErrorDetails(t *testing.T) {
	const issuedToken = "re_newly_issued_secret_98765"
	const issuedSecret = "whsec_newly_issued_secret_98765"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		if strings.HasPrefix(r.URL.Path, "/api-keys") {
			_, _ = fmt.Fprintf(w, `{"statusCode":422,"name":"validation_error","message":"echo %s"}`, issuedToken)
			return
		}
		_, _ = fmt.Fprintf(w, `{"error":"echo %s"}`, issuedSecret)
	}))
	defer server.Close()

	client, err := New("re_configured_key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.APIKeys.Create(t.Context(), Resource{"name": "example"}); !errors.Is(err, ErrAPI) {
		t.Fatalf("APIKeys.Create: %v", err)
	} else {
		assertScrubbed(t, fmt.Sprintf("%v %#v", err, err), issuedToken)
	}
	if _, err := client.Webhooks.RotateSigningSecret(t.Context(), "wh_1"); !errors.Is(err, ErrAPI) {
		t.Fatalf("Webhooks.RotateSigningSecret: %v", err)
	} else {
		assertScrubbed(t, fmt.Sprintf("%v %#v", err, err), issuedSecret)
	}
}

func TestMalformedRedirectLocationOmittedFromTransportError(t *testing.T) {
	const badLocation = "http://[::1:secret-redirect-target"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", badLocation)
		w.WriteHeader(http.StatusFound)
	}))
	defer server.Close()

	client, err := New("re_configured_key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Usage.Get(t.Context())
	if !errors.Is(err, ErrTransport) {
		t.Fatalf("malformed redirect: %v", err)
	}
	assertScrubbed(t, err.Error(), badLocation, "secret-redirect-target", server.URL)
}
