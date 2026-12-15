package laravelresend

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
	"strconv"
	"strings"
	"testing"
	"time"

	resend "github.com/bowerbird-si/laravel-go-resend"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/web"
)

func testOptions(packages ...laravel.Package) laravel.Options {
	return laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_ENV": "testing", "RESEND_ROUTES": "true"}),
		Packages: packages,
	}
}

func TestPackageMailAndFacade(t *testing.T) {
	requests := make(chan resend.SendEmailRequest, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer example-api-key" || r.URL.Path != "/emails" {
			t.Error("the provider received an unexpected endpoint or credential")
		}
		if r.Header.Get("Idempotency-Key") != "example-message" {
			t.Error("the provider did not receive the idempotency key")
		}
		var payload resend.SendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		requests <- payload
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"em_example"}`)
	}))
	defer server.Close()

	var registrations int
	pkg := New(func(cfg *Config) {
		registrations++
		cfg.Middleware = []web.Middleware{web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r)
		})}
		cfg.ClientOptions = []resend.Option{resend.WithUserAgent("example-mailer")}
	})
	options := testOptions(pkg, pkg, New())
	app := laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"RESEND_API_KEY": "example-api-key", "RESEND_BASE_URL": server.URL, "MAIL_MAILER": "resend",
		"SERVICES_RESEND_KEY": "example-fallback-key",
	}))
	if registrations != 1 {
		t.Fatalf("configuration applied %d times, want one registration", registrations)
	}
	ctx := app.Context()
	client, err := Client(ctx)
	if err != nil || client == nil || MustClient(ctx) != client {
		t.Fatalf("client = %v, error = %v", client, err)
	}
	if TransportFrom(ctx).String() != "resend" {
		t.Error("incorrect transport name")
	}
	cfg := ConfigFrom(ctx)
	if cfg.APIKey != "example-api-key" || cfg.BaseURL != server.URL {
		t.Fatal("package did not read application environment")
	}
	cfg.ClientOptions[0] = nil
	cfg.Middleware[0] = nil
	if stored := ConfigFrom(ctx); stored.ClientOptions[0] == nil || stored.Middleware[0] == nil {
		t.Fatal("changing the facade's config snapshot changed the application")
	}

	message := mail.Message{
		From: mail.Addr("sender@example.com"),
		To:   []mail.Address{mail.Addr("recipient@example.com")}, Subject: "Example", Text: "Example body",
		Headers: map[string]string{"rEsEnD-IdEmPoTeNcY-kEy": "example-message"},
	}
	if err := mail.Send(ctx, message); err != nil {
		t.Fatal(err)
	}
	if err := mail.Use("resend").Send(ctx, message); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		select {
		case got := <-requests:
			if got.Text != message.Text || got.From != message.From.Email || len(got.To) != 1 ||
				got.To[0] != message.To[0].Email || len(got.Headers) != 0 {
				t.Errorf("sent message = %#v", got)
			}
		default:
			t.Fatal("the provider did not receive the message")
		}
	}

	other := laraveltest.New(t, testOptions(pkg), laraveltest.Env(map[string]string{
		"SERVICES_RESEND_KEY": "example-fallback-key",
	}))
	if registrations != 2 || ConfigFrom(other.Context()).APIKey != "example-fallback-key" {
		t.Fatal("a second app did not register independently or use the services fallback")
	}
	if MustClient(other.Context()) == client {
		t.Fatal("two applications shared one Resend client")
	}
}

func TestAPIKeyFallbackAndMissing(t *testing.T) {
	options := testOptions(New())
	options.Configure = func(cfg *config.Config, _ *config.Env) {
		cfg.Mail.Resend.Key = "example-framework-key"
	}
	app := laraveltest.New(t, options, laraveltest.Env(map[string]string{"SERVICES_RESEND_KEY": "example-fallback-key"}))
	if ConfigFrom(app.Context()).APIKey != "example-framework-key" {
		t.Fatal("the framework mail config did not take precedence over SERVICES_RESEND_KEY")
	}

	servicesOnly := laraveltest.New(t, testOptions(New()), laraveltest.Env(map[string]string{
		"RESEND_API_KEY": "", "MAIL_RESEND_KEY": "", "SERVICES_RESEND_KEY": "example-fallback-key",
	}))
	if ConfigFrom(servicesOnly.Context()).APIKey != "example-fallback-key" {
		t.Fatal("expected SERVICES_RESEND_KEY to supply the key")
	}

	withoutKey := laraveltest.New(t, testOptions(New()))
	ctx := withoutKey.Context()
	for _, resolve := range []func() error{
		func() error { _, err := Client(ctx); return err },
		func() error { return TransportFrom(ctx).Send(ctx, &mail.Email{}) },
		func() error {
			return mail.Use("resend").Send(ctx, mail.Message{
				To: []mail.Address{mail.Addr("recipient@example.com")}, Text: "Example",
			})
		},
	} {
		if err := resolve(); !errors.Is(err, ErrAPIKeyMissing) {
			t.Fatalf("missing key error = %v", err)
		}
	}
	defer func() {
		if recovered := recover(); recovered != ErrAPIKeyMissing {
			t.Errorf("MustClient panic = %v, want ErrAPIKeyMissing", recovered)
		}
	}()
	MustClient(ctx)
}

func TestConfigValidation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		configure func(*Config)
		env       map[string]string
	}{
		{name: "negative tolerance", configure: func(c *Config) { c.WebhookTolerance = -time.Second }},
		{name: "negative body cap", configure: func(c *Config) { c.MaxWebhookBodyBytes = -1 }},
		{name: "invalid URL", configure: func(c *Config) { c.BaseURL = "https://example.test?unexpected" }},
		{name: "invalid secret", configure: func(c *Config) { c.WebhookSecret = "whsec_invalid!" }},
		{name: "negative environment tolerance", env: map[string]string{"RESEND_WEBHOOK_TOLERANCE": "-1"}},
		{name: "overflowing environment tolerance", env: map[string]string{"RESEND_WEBHOOK_TOLERANCE": "9223372036854775807"}},
		{name: "fractional environment tolerance", env: map[string]string{"RESEND_WEBHOOK_TOLERANCE": "0.5"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := testOptions(New(tc.configure))
			options.Env = options.Env.With(tc.env)
			app, err := laravel.New(options)
			if err == nil {
				_ = app.Close()
				t.Fatal("expected invalid configuration to prevent startup")
			}
		})
	}
}

const (
	testWebhookSecret = "whsec_ZXhhbXBsZS10ZXN0LXNpZ25pbmcta2V5"
	testPayload       = "{ \"type\":\"email.sent\", \"data\":{\"id\":9007199254740993} }\n"
)

var testNow = time.Unix(1750000000, 0)

func signedRequest(t *testing.T, path, body string) *http.Request {
	t.Helper()
	v, err := resend.NewWebhookVerifier(testWebhookSecret)
	if err != nil {
		t.Fatal(err)
	}
	signature, err := v.Sign("msg_example", testNow.Unix(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Svix-Id", "msg_example")
	req.Header.Set("Svix-Timestamp", strconv.FormatInt(testNow.Unix(), 10))
	req.Header.Set("Svix-Signature", signature)
	return req
}

func TestSignedWebhookDispatchesListener(t *testing.T) {
	var received []EmailSent
	options := testOptions(New(func(cfg *Config) {
		cfg.Clock = func() time.Time { return testNow }
		cfg.AllowUnverifiedWebhooks = true // The configured secret still requires verification.
	}))
	options.Listeners = []laravel.Listener{laravel.Listen(func(ctx context.Context, e EmailSent) error {
		received = append(received, e)
		if headers, ok := VerifiedHeaders(ctx); !ok || headers != e.Headers {
			t.Error("listener context does not carry the signed headers")
		}
		return nil
	})}
	app := laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"RESEND_WEBHOOK_SECRET": testWebhookSecret, "RESEND_WEBHOOK_TOLERANCE": "30",
	}))
	if cfg := ConfigFrom(app.Context()); cfg.WebhookTolerance != 30*time.Second {
		t.Errorf("webhook tolerance = %s", cfg.WebhookTolerance)
	}

	signed := signedRequest(t, "/resend/webhook", testPayload)
	got := app.Do(signed).AssertStatus(http.StatusOK)
	if got.Body != "Webhook handled" || len(received) != 1 {
		t.Fatalf("response body = %q, listener received %d events", got.Body, len(received))
	}
	ev := received[0]
	data, ok := ev.Payload["data"].(map[string]any)
	if !ok || data["id"] != json.Number("9007199254740993") || string(ev.RawPayload) != testPayload ||
		ev.Headers.SvixID != signed.Header.Get("Svix-Id") ||
		ev.Headers.SvixTimestamp != signed.Header.Get("Svix-Timestamp") ||
		ev.Headers.SvixSignature != signed.Header.Get("Svix-Signature") {
		t.Fatal("the listener did not receive the exact signed payload and headers")
	}
	app.PostBody("/resend/webhook", "application/json", []byte(testPayload)).AssertStatus(http.StatusForbidden)
	for _, invalid := range []string{`{"type":`, `{"type":null}`, `{"type":"email.sent"} {}`, `["email.sent"]`} {
		res := app.Do(signedRequest(t, "/resend/webhook", invalid)).AssertStatus(http.StatusBadRequest)
		if res.Body != "Invalid payload" {
			t.Errorf("invalid signed envelope returned %q", res.Body)
		}
	}
	app.Get("/resend/webhook").AssertStatus(http.StatusMethodNotAllowed)
	if len(received) != 1 {
		t.Fatal("an unauthenticated or non-POST request dispatched an event")
	}
}

func TestWebhookRouteConfiguration(t *testing.T) {
	var middlewareCalls int
	pkg := New(func(cfg *Config) {
		cfg.AllowUnverifiedWebhooks = true
		cfg.Middleware = []web.Middleware{web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			middlewareCalls++
			return next(r).WithHeader("X-Example-Middleware", "ran")
		})}
	})
	app := laraveltest.New(t, testOptions(pkg), laraveltest.Env(map[string]string{
		"RESEND_PATH": "/custom/hooks/", "RESEND_DOMAIN": "hooks.example.test",
	}))
	fake := eventtest.New(app)
	app.PostBody("http://other.example.test/custom/hooks/webhook", "application/json", []byte(testPayload)).AssertStatus(http.StatusNotFound)
	app.PostBody("http://hooks.example.test/resend/webhook", "application/json", []byte(testPayload)).AssertStatus(http.StatusNotFound)
	res := app.PostBody("http://hooks.example.test/custom/hooks/webhook", "application/json", []byte(testPayload)).AssertStatus(http.StatusOK)
	if middlewareCalls != 1 || res.Header.Get("X-Example-Middleware") != "ran" ||
		!strings.HasSuffix(app.Route("resend.webhook"), "/custom/hooks/webhook") {
		t.Fatal("the named route or its configured middleware was not installed")
	}
	fake.AssertDispatched(func(e EmailSent) bool { return len(e.Headers.Map()) == 0 })

	disabled := laraveltest.New(t, testOptions(New()), laraveltest.Env(map[string]string{"RESEND_ROUTES": "false"}))
	disabled.PostBody("/resend/webhook", "application/json", []byte(testPayload)).AssertStatus(http.StatusNotFound)

	defaults := laraveltest.New(t, testOptions(New()))
	failed := eventtest.New(defaults)
	defaults.Do(signedRequest(t, "/resend/webhook", testPayload)).AssertStatus(http.StatusForbidden)
	if events := failed.Dispatched[any](); len(events) != 0 {
		t.Fatal("the package dispatched an event without a webhook secret")
	}
}

func TestWebhookBodyAndHeaderGuards(t *testing.T) {
	pkg := New(func(cfg *Config) {
		cfg.WebhookSecret = testWebhookSecret
		cfg.Clock = func() time.Time { return testNow }
		cfg.MaxWebhookBodyBytes = int64(len(testPayload))
	})
	app := laraveltest.New(t, testOptions(pkg))
	fake := eventtest.New(app)
	for _, name := range []string{"Svix-Id", "Svix-Timestamp", "Svix-Signature"} {
		t.Run("duplicate "+name, func(t *testing.T) {
			req := signedRequest(t, "/resend/webhook", testPayload)
			req.Header.Add(name, req.Header.Get(name))
			app.Do(req).AssertStatus(http.StatusForbidden)
		})
	}
	oversized := signedRequest(t, "/resend/webhook", testPayload+" ")
	app.Do(oversized).AssertStatus(http.StatusRequestEntityTooLarge)
	oversized = signedRequest(t, "/resend/webhook", testPayload+" ")
	oversized.ContentLength = -1
	app.Do(oversized).AssertStatus(http.StatusRequestEntityTooLarge)

	for _, trailer := range []bool{false, true} {
		req := signedRequest(t, "/resend/webhook", testPayload)
		if trailer {
			req.Trailer = http.Header{"Example": nil}
		} else {
			req.Body = io.NopCloser(errorReader{})
		}
		app.Do(req).AssertStatus(http.StatusBadRequest)
	}
	if got := fake.Dispatched[any](); len(got) != 0 {
		t.Fatalf("dispatched %d invalid deliveries", len(got))
	}
	app.Do(signedRequest(t, "/resend/webhook", testPayload)).AssertStatus(http.StatusOK)
	fake.AssertDispatched[EmailSent]()
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestSecretRedaction(t *testing.T) {
	cfg := Config{APIKey: "example-api-key", WebhookSecret: testWebhookSecret}
	verifier, err := resend.NewWebhookVerifier(testWebhookSecret)
	if err != nil {
		t.Fatal(err)
	}
	middleware := NewVerifyWebhookSignature(verifier)
	for _, item := range []any{cfg, &cfg, *middleware, middleware} {
		for _, verb := range []string{"%v", "%#v", "%+v", "%s", "%q", "%x"} {
			assertRedacted(t, fmt.Sprintf(verb, item))
		}
		var log bytes.Buffer
		slog.New(slog.NewJSONHandler(&log, nil)).Info("example", "item", item)
		assertRedacted(t, log.String())
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), cfg.APIKey) || strings.Contains(string(encoded), cfg.WebhookSecret) {
		t.Fatal("configuration JSON exposed credentials")
	}
}

func assertRedacted(t *testing.T, output string) {
	t.Helper()
	if strings.Contains(output, "example-api-key") || strings.Contains(output, testWebhookSecret) ||
		!strings.Contains(output, "[REDACTED]") {
		t.Error("credential redaction missing")
	}
}
