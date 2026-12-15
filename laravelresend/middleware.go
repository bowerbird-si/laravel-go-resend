package laravelresend

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	resend "github.com/bowerbird-si/laravel-go-resend"
	"go.laravel.com/web"
)

// DefaultMaxBodyBytes is the default maximum accepted webhook body size in bytes.
// PHP equivalent: no body cap in Resend\Laravel\Http\Middleware\VerifyWebhookSignature.
const DefaultMaxBodyBytes int64 = 1 << 20

// WebhookHeaders contains the Svix delivery headers.
// PHP equivalent: the headers array passed to Resend\Laravel\Events classes.
type WebhookHeaders struct {
	// SvixID identifies the webhook delivery. PHP equivalent: headers['svix-id'].
	SvixID string
	// SvixTimestamp holds the signed Unix timestamp. PHP equivalent: headers['svix-timestamp'].
	SvixTimestamp string
	// SvixSignature contains the signature list. PHP equivalent: headers['svix-signature'].
	SvixSignature string
}

// Map returns the non-empty Svix headers in a new map.
// PHP equivalent: the headers array from WebhookController::handleWebhook.
func (h WebhookHeaders) Map() map[string]string {
	values := make(map[string]string, 3)
	for name, value := range map[string]string{
		"svix-id": h.SvixID, "svix-timestamp": h.SvixTimestamp, "svix-signature": h.SvixSignature,
	} {
		if value != "" {
			values[name] = value
		}
	}
	return values
}

type verifiedKey struct{}

type verifiedWebhook struct {
	headers WebhookHeaders
	body    []byte
}

// VerifiedHeaders returns the authenticated Svix headers from ctx, if present.
// PHP equivalent: the transformed headers checked by VerifyWebhookSignature::handle.
func VerifiedHeaders(ctx context.Context) (WebhookHeaders, bool) {
	verified, ok := ctx.Value(verifiedKey{}).(verifiedWebhook)
	return verified.headers, ok
}

// VerifyWebhookSignature authenticates a webhook before calling the next handler.
// PHP equivalent: Resend\Laravel\Http\Middleware\VerifyWebhookSignature.
type VerifyWebhookSignature struct {
	verifier *resend.WebhookVerifier
	maxBytes int64
}

var _ web.Middleware = (*VerifyWebhookSignature)(nil)

// NewVerifyWebhookSignature uses verifier with [DefaultMaxBodyBytes]. A nil
// verifier denies requests. PHP equivalent: constructing VerifyWebhookSignature middleware.
func NewVerifyWebhookSignature(verifier *resend.WebhookVerifier) *VerifyWebhookSignature {
	return &VerifyWebhookSignature{verifier: verifier, maxBytes: DefaultMaxBodyBytes}
}

// WithMaxBodyBytes returns a copy with the given body cap. A negative cap denies
// requests. PHP equivalent: no body cap in VerifyWebhookSignature::handle.
func (m VerifyWebhookSignature) WithMaxBodyBytes(limit int64) *VerifyWebhookSignature {
	m.maxBytes = limit
	return &m
}

// WithClock returns a copy that verifies against clock. Nil keeps the verifier's
// clock. PHP equivalent: supplying the clock used by Resend\WebhookSignature::verify.
func (m VerifyWebhookSignature) WithClock(clock func() time.Time) *VerifyWebhookSignature {
	if m.verifier != nil && clock != nil {
		copy := *m.verifier
		_ = resend.WithWebhookClock(clock)(&copy)
		m.verifier = &copy
	}
	return &m
}

// String redacts the signing secret used by PHP's VerifyWebhookSignature middleware.
func (m VerifyWebhookSignature) String() string {
	return fmt.Sprintf("laravelresend.VerifyWebhookSignature{MaxBodyBytes: %d, Secret: [REDACTED]}", m.maxBytes)
}

// GoString redacts the VerifyWebhookSignature signing secret for Go syntax formatting.
func (m VerifyWebhookSignature) GoString() string { return m.String() }

// Format redacts the VerifyWebhookSignature signing secret for every fmt verb.
func (m VerifyWebhookSignature) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, m.String()) }

// LogValue redacts the VerifyWebhookSignature signing secret in structured logs.
func (m VerifyWebhookSignature) LogValue() slog.Value { return slog.StringValue(m.String()) }

// Handle verifies the exact request bytes and attaches their authenticated headers.
// PHP equivalent: VerifyWebhookSignature::handle.
func (m *VerifyWebhookSignature) Handle(r *web.Request, next web.Next) *web.Response {
	if m == nil || m.verifier == nil || m.maxBytes < 0 {
		return web.Abort(http.StatusForbidden)
	}
	body, status := readWebhookBody(r.Request, m.maxBytes)
	if status != 0 {
		return web.Abort(status)
	}
	headers, err := readWebhookHeaders(r.Header)
	if err == nil {
		err = m.verifier.VerifyValues(body, headers.SvixID, headers.SvixTimestamp, headers.SvixSignature)
	}
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: err})
	}

	if r.Body != nil {
		_ = r.Body.Close()
	}
	request := r.WithContext(context.WithValue(r.Context(), verifiedKey{}, verifiedWebhook{headers, body}))
	request.Body = io.NopCloser(bytes.NewReader(body))
	return next(request)
}

func readWebhookHeaders(header http.Header) (WebhookHeaders, error) {
	var result WebhookHeaders
	for name, target := range map[string]*string{
		"svix-id": &result.SvixID, "svix-timestamp": &result.SvixTimestamp, "svix-signature": &result.SvixSignature,
	} {
		var count int
		for key, values := range header {
			if !strings.EqualFold(key, name) || len(values) == 0 {
				continue
			}
			if count != 0 || len(values) != 1 {
				return WebhookHeaders{}, resend.ErrDuplicateWebhookHeaders
			}
			*target = values[0]
			count++
		}
	}
	return result, nil
}

func readWebhookBody(r *http.Request, maxBytes int64) ([]byte, int) {
	if len(r.Trailer) != 0 || r.Header.Get("Trailer") != "" {
		return nil, http.StatusBadRequest
	}
	if r.ContentLength > maxBytes {
		return nil, http.StatusRequestEntityTooLarge
	}
	if r.Body == nil {
		return nil, 0
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, min(maxBytes, math.MaxInt64-1)+1))
	if int64(len(data)) > maxBytes {
		return nil, http.StatusRequestEntityTooLarge
	}
	if err != nil || len(r.Trailer) != 0 {
		return nil, http.StatusBadRequest
	}
	return data, 0
}
