// Source: resend/resend-php v1.20.0, WebhookSignature.php (MIT).

package resend

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultWebhookTolerance is the maximum age or clock skew allowed by default.
	// PHP equivalent: the default tolerance in Resend\WebhookSignature::verify.
	DefaultWebhookTolerance = 300 * time.Second
	// MaxWebhookSignatures caps the number of versioned candidates examined per webhook.
	MaxWebhookSignatures = 64
)

// WebhookOption configures verification at construction. PHP equivalent: Resend\WebhookSignature::verify's options.
type WebhookOption func(*WebhookVerifier) error

// WithWebhookTolerance sets the maximum age or clock skew. PHP equivalent: the tolerance argument to Resend\WebhookSignature::verify.
func WithWebhookTolerance(tolerance time.Duration) WebhookOption {
	return func(v *WebhookVerifier) error {
		if tolerance < 0 {
			return fmt.Errorf("%w: webhook tolerance must be nonnegative", ErrInvalidArgument)
		}
		v.tolerance = tolerance
		return nil
	}
}

// WithWebhookClock supplies the current time, for example a fixed clock in tests.
// No PHP equivalent.
func WithWebhookClock(clock func() time.Time) WebhookOption {
	return func(v *WebhookVerifier) error {
		if clock == nil {
			return fmt.Errorf("%w: webhook clock is nil", ErrInvalidArgument)
		}
		v.clock = clock
		return nil
	}
}

// WebhookVerifier verifies Svix signatures over raw webhook bytes. PHP equivalent: Resend\WebhookSignature.
type WebhookVerifier struct {
	secret    []byte
	tolerance time.Duration
	clock     func() time.Time
}

// String returns the verifier's redacted description.
func (WebhookVerifier) String() string { return "resend.WebhookVerifier(" + redacted + ")" }

// GoString returns a redacted Go representation of the verifier.
func (v WebhookVerifier) GoString() string { return v.String() }

// Format writes the verifier's redacted description for any fmt verb.
func (v WebhookVerifier) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, v.String()) }

// LogValue gives structured loggers the redacted description of the verifier.
func (v WebhookVerifier) LogValue() slog.Value { return slog.StringValue(v.String()) }

// NewWebhookVerifier decodes the base64 secret, accepting the optional whsec_ prefix.
// PHP equivalent: Resend\WebhookSignature::getSecret.
func NewWebhookVerifier(secret string, opts ...WebhookOption) (*WebhookVerifier, error) {
	encoded := strings.TrimPrefix(secret, "whsec_")
	if strings.ContainsAny(encoded, "\r\n") {
		return nil, webhookFailure(ErrInvalidWebhookSecret)
	}
	key, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(key) == 0 {
		return nil, webhookFailure(ErrInvalidWebhookSecret)
	}
	v := &WebhookVerifier{secret: key, tolerance: DefaultWebhookTolerance, clock: time.Now}
	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("%w: nil webhook option", ErrInvalidArgument)
		}
		if err := opt(v); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func webhookFailure(reason error) error { return &WebhookVerificationError{Reason: reason} }

// Verify checks an unmodified webhook body and its HTTP headers.
// PHP equivalent: Resend\WebhookSignature::verify.
func (v WebhookVerifier) Verify(payload []byte, headers http.Header) error {
	var values [3]string
	var present [3]bool
	for name, entries := range headers {
		index := webhookHeaderIndex(name)
		if index < 0 || len(entries) == 0 {
			continue
		}
		if present[index] || len(entries) > 1 {
			return webhookFailure(ErrDuplicateWebhookHeaders)
		}
		values[index], present[index] = entries[0], true
	}
	return v.VerifyValues(payload, values[0], values[1], values[2])
}

// VerifyMap checks a webhook using case-insensitive header names.
// PHP equivalent: Resend\WebhookSignature::verify with an associative header array.
func (v WebhookVerifier) VerifyMap(payload []byte, headers map[string]string) error {
	httpHeaders := make(http.Header, 3)
	for name, value := range headers {
		if webhookHeaderIndex(name) >= 0 {
			httpHeaders.Add(name, value)
		}
	}
	return v.Verify(payload, httpHeaders)
}

func webhookHeaderIndex(name string) int {
	switch {
	case strings.EqualFold(name, "svix-id"):
		return 0
	case strings.EqualFold(name, "svix-timestamp"):
		return 1
	case strings.EqualFold(name, "svix-signature"):
		return 2
	default:
		return -1
	}
}

// VerifyValues checks the three Svix header values against the raw payload.
// PHP equivalent: Resend\WebhookSignature::verify.
func (v WebhookVerifier) VerifyValues(payload []byte, id, timestamp, signature string) error {
	if len(v.secret) == 0 || v.clock == nil {
		return webhookFailure(ErrInvalidWebhookSecret)
	}
	if strings.TrimSpace(id) == "" || timestamp == "" || strings.TrimSpace(signature) == "" {
		return webhookFailure(ErrMissingWebhookHeaders)
	}
	if strings.ContainsFunc(timestamp, func(r rune) bool { return r < '0' || r > '9' }) {
		return webhookFailure(ErrInvalidWebhookTimestamp)
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return webhookFailure(ErrInvalidWebhookTimestamp)
	}
	now := v.clock().Unix()
	tolerance := uint64(v.tolerance / time.Second)
	// In the ordered branch, unsigned subtraction is the exact nonnegative
	// distance between signed timestamps, including across Unix epoch zero.
	if ts < now && uint64(now)-uint64(ts) > tolerance {
		return webhookFailure(ErrWebhookTimestampTooOld)
	}
	if ts > now && uint64(ts)-uint64(now) > tolerance {
		return webhookFailure(ErrWebhookTimestampTooNew)
	}

	expected := v.signature(id, timestamp, payload)
	matched := 0
	count := 0
	for candidate := range strings.SplitSeq(signature, " ") {
		if candidate == "" {
			continue
		}
		count++
		if count > MaxWebhookSignatures {
			return webhookFailure(ErrWebhookSignatureMismatch)
		}
		version, digest, valid := strings.Cut(candidate, ",")
		if valid && version == "v1" {
			matched |= subtle.ConstantTimeCompare([]byte(digest), []byte(expected))
		}
	}
	if matched == 0 {
		return webhookFailure(ErrWebhookSignatureMismatch)
	}
	return nil
}

// Sign returns a versioned Svix signature, for example to construct a local test event.
// PHP equivalent: Resend\WebhookSignature::sign.
func (v WebhookVerifier) Sign(id string, timestamp int64, payload []byte) (string, error) {
	if len(v.secret) == 0 {
		return "", webhookFailure(ErrInvalidWebhookSecret)
	}
	if strings.TrimSpace(id) == "" {
		return "", webhookFailure(ErrMissingWebhookHeaders)
	}
	if timestamp < 0 {
		return "", webhookFailure(ErrInvalidWebhookTimestamp)
	}
	return "v1," + v.signature(id, strconv.FormatInt(timestamp, 10), payload), nil
}

func (v WebhookVerifier) signature(id, timestamp string, payload []byte) string {
	mac := hmac.New(sha256.New, v.secret)
	_, _ = io.WriteString(mac, id)
	_, _ = io.WriteString(mac, ".")
	_, _ = io.WriteString(mac, timestamp)
	_, _ = io.WriteString(mac, ".")
	_, _ = mac.Write(payload)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature verifies one webhook from its secret and HTTP headers.
// PHP equivalent: Resend\WebhookSignature::verify.
func VerifyWebhookSignature(payload []byte, headers http.Header, secret string, opts ...WebhookOption) error {
	v, err := NewWebhookVerifier(secret, opts...)
	if err != nil {
		return err
	}
	return v.Verify(payload, headers)
}
