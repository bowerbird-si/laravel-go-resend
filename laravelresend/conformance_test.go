package laravelresend

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	resend "github.com/bowerbird-si/laravel-go-resend"
	laravel "go.laravel.com"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	laravelmail "go.laravel.com/mail"
	"go.laravel.com/web"
)

func loadFixture[T any](t *testing.T, name string) T {
	t.Helper()
	data, err := os.ReadFile("../testdata/conformance/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture T
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func TestConformanceConfigDefaults(t *testing.T) {
	fixture := loadFixture[struct {
		Cases []struct {
			ID      string
			Path    []string
			Default any
		}
	}](t, "config-defaults")
	if len(fixture.Cases) != 7 {
		t.Fatalf("config fixture count = %d, want 7", len(fixture.Cases))
	}
	cfg := DefaultConfig()
	nullable := func(value string) any {
		if value == "" {
			return nil
		}
		return value
	}
	defaults := map[string]any{
		"api_key": nullable(cfg.APIKey), "routes": cfg.Routes, "domain": nullable(cfg.Domain),
		"path": cfg.Path, "webhook.secret": nullable(cfg.WebhookSecret),
		"webhook.tolerance": json.Number(strconv.FormatInt(int64(cfg.WebhookTolerance/time.Second), 10)),
		"middleware":        make([]any, len(cfg.Middleware)),
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			got, ok := defaults[strings.Join(tc.Path, ".")]
			if !ok || !reflect.DeepEqual(got, tc.Default) {
				t.Errorf("config %v = %#v, want %#v", tc.Path, got, tc.Default)
			}
		})
	}
}

type adapterFixture struct {
	TransportCases  []transportCase  `json:"transport_cases"`
	MiddlewareCases []middlewareCase `json:"middleware_cases"`
	ControllerCases []controllerCase `json:"controller_cases"`
}

type transportCase struct {
	ID    string
	Input struct {
		From, Subject, HTML, Text string
		To, CC, BCC               []string
		ReplyTo                   []string `json:"reply_to"`
		Headers                   map[string]string
		Tags                      []resend.Tag
		Attachments               []struct {
			Filename    string
			ContentType string `json:"content_type"`
			Body        string
			Inline      bool
			ContentID   string `json:"content_id"`
		}
		MockError json.RawMessage `json:"mock_error"`
	}
	SentParams  map[string]any  `json:"sent_params"`
	SentOptions json.RawMessage `json:"sent_options"`
	EmailID     string          `json:"resend_email_id_header"`
	Error       string
}

type middlewareCase struct {
	ID        string
	Secret    string
	Tolerance int64
	Now       int64
	Payload   string
	Headers   map[string]string
	Status    int
	Body      *string
	Error     string
}

type controllerCase struct {
	ID          string
	EventType   string `json:"event_type"`
	RequestBody string `json:"request_body"`
	Status      int
	Body        string
	Dispatched  []struct {
		Event   string
		Payload json.RawMessage
		Headers json.RawMessage
	}
}

func TestConformanceTransport(t *testing.T) {
	cases := loadFixture[adapterFixture](t, "laravel-adapter").TransportCases
	if len(cases) != 6 {
		t.Fatalf("transport fixture count = %d, want 6", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			email := fixtureEmail(t, tc)
			var options struct {
				IdempotencyKey string `json:"idempotency_key"`
			}
			if !bytes.Equal(tc.SentOptions, []byte("[]")) {
				if err := json.Unmarshal(tc.SentOptions, &options); err != nil {
					t.Fatal(err)
				}
			}
			status := http.StatusOK
			response := []byte(`{"id":` + strconv.Quote(tc.EmailID) + `}`)
			if tc.Input.MockError != nil {
				var failure struct{ StatusCode int }
				if err := json.Unmarshal(tc.Input.MockError, &failure); err != nil {
					t.Fatal(err)
				}
				status, response = failure.StatusCode, tc.Input.MockError
			}

			type sentRequest struct {
				Method, Path, IdempotencyKey string
				Params                       map[string]any
				Err                          error
			}
			requests := make(chan sentRequest, 1)
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got := sentRequest{Method: r.Method, Path: r.URL.Path, IdempotencyKey: r.Header.Get("Idempotency-Key")}
				got.Err = json.NewDecoder(r.Body).Decode(&got.Params)
				requests <- got
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write(response)
			}))
			defer provider.Close()
			client, err := resend.New("example-api-key", resend.WithBaseURL(provider.URL))
			if err != nil {
				t.Fatal(err)
			}
			sendErr := NewTransport(client).Send(t.Context(), email)
			if tc.Error == "" {
				if sendErr != nil {
					t.Fatal(sendErr)
				}
			} else {
				var rejection *laravelmail.RejectedError
				if !errors.As(sendErr, &rejection) || !errors.Is(sendErr, resend.ErrAPI) ||
					rejection.Status != status || rejection.Provider != "Resend" || sendErr.Error() != tc.Error {
					t.Fatalf("transport error = %v, want Resend HTTP %d: %s", sendErr, status, tc.Error)
				}
			}
			if got := email.Headers[emailIDHeader]; got != tc.EmailID {
				t.Errorf("Resend email ID = %q, want %q", got, tc.EmailID)
			}

			select {
			case got := <-requests:
				if got.Method != http.MethodPost || got.Path != "/emails" || got.Err != nil {
					t.Errorf("request = %s %s, decode error = %v", got.Method, got.Path, got.Err)
				}
				if got.IdempotencyKey != options.IdempotencyKey {
					t.Errorf("idempotency key = %q, want %q", got.IdempotencyKey, options.IdempotencyKey)
				}
				// The Go client omits absent optional fields. PHP includes
				// them as null bodies and empty collections in its parameters.
				for _, field := range []string{"bcc", "cc", "headers", "reply_to", "tags", "attachments"} {
					if _, exists := got.Params[field]; !exists {
						got.Params[field] = []any{}
					}
				}
				for _, field := range []string{"html", "text"} {
					if _, exists := got.Params[field]; !exists {
						got.Params[field] = nil
					}
				}
				if !reflect.DeepEqual(got.Params, tc.SentParams) {
					t.Errorf("parameters = %#v\nwant %#v", got.Params, tc.SentParams)
				}
			default:
				t.Fatal("no request sent to the Resend API")
			}
		})
	}
}

func fixtureEmail(t *testing.T, tc transportCase) *laravelmail.Email {
	t.Helper()
	parse := func(value string) laravelmail.Address {
		addr, err := mail.ParseAddress(value)
		if err != nil {
			t.Fatal(err)
		}
		return laravelmail.Addr(addr.Address, addr.Name)
	}
	parseMany := func(values []string) []laravelmail.Address {
		var parsed []laravelmail.Address
		for _, value := range values {
			parsed = append(parsed, parse(value))
		}
		return parsed
	}
	in := tc.Input
	email := &laravelmail.Email{
		From: parse(in.From), To: parseMany(in.To), CC: parseMany(in.CC), BCC: parseMany(in.BCC),
		ReplyTo: parseMany(in.ReplyTo), Subject: in.Subject, HTML: in.HTML, Text: in.Text,
		Headers: in.Headers, Tags: make(map[string]string),
	}
	for _, tag := range in.Tags {
		email.Tags[tag.Name] = tag.Value
	}
	for _, att := range in.Attachments {
		// Laravel restores ContentID from this representation for queued mail.
		data, err := json.Marshal(map[string]any{
			"name": att.Filename, "content_type": att.ContentType, "data": []byte(att.Body),
			"content_id": att.ContentID,
		})
		if err != nil {
			t.Fatal(err)
		}
		var attachment laravelmail.Attachment
		if err := json.Unmarshal(data, &attachment); err != nil {
			t.Fatal(err)
		}
		if att.Inline != (attachment.ContentID() != "") {
			t.Fatalf("attachment %q inline metadata differs from fixture", att.Filename)
		}
		email.Attachments = append(email.Attachments, attachment)
	}
	return email
}

func TestConformanceWebhookMiddleware(t *testing.T) {
	cases := loadFixture[adapterFixture](t, "laravel-adapter").MiddlewareCases
	if len(cases) != 3 {
		t.Fatalf("middleware fixture count = %d, want 3", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			verifier, err := resend.NewWebhookVerifier(tc.Secret, resend.WithWebhookTolerance(time.Duration(tc.Tolerance)*time.Second))
			if err != nil {
				t.Fatal(err)
			}
			middleware := NewVerifyWebhookSignature(verifier).WithClock(func() time.Time { return time.Unix(tc.Now, 0) })
			request := httptest.NewRequest(http.MethodPost, "/resend/webhook", strings.NewReader(tc.Payload))
			for name, value := range tc.Headers {
				request.Header.Set(name, value)
			}
			called := false
			res := middleware.Handle(web.NewRequest(request), func(r *web.Request) *web.Response {
				called = true
				raw, err := io.ReadAll(r.Body)
				if err != nil || string(raw) != tc.Payload {
					t.Errorf("downstream body = %q, error = %v", raw, err)
				}
				got, ok := VerifiedHeaders(r)
				if !ok || !reflect.DeepEqual(got.Map(), tc.Headers) {
					t.Errorf("verified headers = %v, present = %t", got.Map(), ok)
				}
				return web.Text("OK")
			})
			if res.Status != tc.Status || called != (tc.Body != nil) {
				t.Errorf("status = %d, next called = %t, want %d", res.Status, called, tc.Status)
			}
			if tc.Body != nil && string(res.Body) != *tc.Body {
				t.Errorf("body = %q, want %q", res.Body, *tc.Body)
			}
			switch tc.Error {
			case "":
				if res.Cause() != nil {
					t.Error(res.Cause())
				}
			case "No signatures found matching the expected signature":
				if !errors.Is(res.Cause(), resend.ErrWebhookSignatureMismatch) {
					t.Errorf("error = %v, want signature mismatch", res.Cause())
				}
			case "Message timestamp too old":
				if !errors.Is(res.Cause(), resend.ErrWebhookTimestampTooOld) {
					t.Errorf("error = %v, want stale timestamp", res.Cause())
				}
			default:
				t.Fatalf("unexpected fixture error %q", tc.Error)
			}
		})
	}
}

func TestConformanceWebhookController(t *testing.T) {
	cases := loadFixture[adapterFixture](t, "laravel-adapter").ControllerCases
	if len(cases) != 41 {
		t.Fatalf("controller fixture count = %d, want 41", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			app := laraveltest.New(t, laravel.Options{
				Packages: []laravel.Package{New(func(cfg *Config) {
					cfg.WebhookSecret = ""
					cfg.AllowUnverifiedWebhooks = true
				})},
			}, laraveltest.Env(map[string]string{"RESEND_ROUTES": "true", "RESEND_PATH": "resend"}))
			dispatched := eventtest.New(app)
			body := tc.RequestBody
			client := app.Client
			var headers map[string]string
			if len(tc.Dispatched) == 1 {
				want := tc.Dispatched[0]
				if body == "" {
					body = string(want.Payload)
				}
				if !bytes.Equal(want.Headers, []byte("[]")) {
					if err := json.Unmarshal(want.Headers, &headers); err != nil {
						t.Fatal(err)
					}
					for name, value := range headers {
						client = client.WithHeader(name, value)
					}
				}
			}
			res := client.PostBody("/resend/webhook", "application/json", []byte(body))
			res.AssertStatus(tc.Status)
			if res.Body != tc.Body {
				t.Errorf("response body = %q, want %q", res.Body, tc.Body)
			}
			got := dispatched.Dispatched[any]()
			if len(got) != len(tc.Dispatched) {
				t.Fatalf("dispatched %d events, want %d", len(got), len(tc.Dispatched))
			}
			for i, value := range got {
				ev, ok := value.(WebhookEvent)
				if !ok {
					t.Fatalf("dispatched %T, want WebhookEvent", value)
				}
				want := tc.Dispatched[i]
				wantType := strings.TrimPrefix(want.Event, `Resend\Laravel\Events\`)
				if typ := reflect.TypeOf(ev); typ.Name() != wantType || typ.PkgPath() != reflect.TypeFor[WebhookPayload]().PkgPath() {
					t.Errorf("event type = %T, want %s", ev, wantType)
				}
				data := reflect.ValueOf(ev).FieldByName("WebhookPayload").Interface().(WebhookPayload)
				var payload map[string]any
				decoder := json.NewDecoder(bytes.NewReader(want.Payload))
				decoder.UseNumber()
				if err := decoder.Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if ev.EventType() != payload["type"] || (tc.EventType != "" && ev.EventType() != tc.EventType) {
					t.Errorf("event discriminator = %q, want %q", ev.EventType(), payload["type"])
				}
				if !reflect.DeepEqual(data.Payload, payload) || string(data.RawPayload) != body {
					t.Errorf("dispatched payload = %#v, raw = %q, want %s", data.Payload, data.RawPayload, body)
				}
				if len(headers) == 0 {
					headers = map[string]string{}
				}
				if !reflect.DeepEqual(data.Headers.Map(), headers) {
					t.Errorf("dispatched headers = %v, want %v", data.Headers.Map(), headers)
				}
			}
		})
	}
}
