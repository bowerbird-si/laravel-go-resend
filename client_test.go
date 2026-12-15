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
	"strings"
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
	if !strings.Contains(err.Error(), redacted) {
		t.Fatal("missing redaction in transport error")
	}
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
		{"string", `{"error":"example-api-key"}`, "application/json", ErrAPI, 422, "", redacted},
		{"charset", `{"statusCode":400,"name":"invalid_parameter","message":"example-api-key"}`, "application/json; charset=utf-8", ErrAPI, 400, "invalid_parameter", redacted},
		{"non-json", strings.Repeat("x", 198) + key + strings.Repeat("x", 300), "text/plain", ErrUnserializableResponse, 0, "", ""},
		{"invalid-json", `{"message":"example-api-key"`, "application/json", ErrUnserializableResponse, 0, "", ""},
		{"empty-json", "", "application/json", ErrUnserializableResponse, 0, "", ""},
		{"unknown-name", `{"name":"new_error"}`, "application/json", nil, 0, "", ""},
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
		err := parseErrorResponse(400, "application/json", body, "")
		if !errors.As(err, &api) || api.Name != name || api.StatusCode != 429 || api.HTTPStatus != 400 {
			t.Errorf("%s: %v", name, err)
		}
	}
}
