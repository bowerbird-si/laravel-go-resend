package resend

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	testWebhookSecret    = "whsec_ZXhhbXBsZS1zaWduaW5n"
	testWebhookID        = "example-delivery"
	testWebhookTime      = 1700000000
	testWebhookSignature = "v1,qEatqVgRAaM8NhHpfB9YGnuOG1nKR4JGJFuR/br0Ro4="
)

func TestWebhookVerification(t *testing.T) {
	payload := []byte(`{"type":"email.sent"}`)
	v := testVerifier(t)
	ts := strconv.FormatInt(testWebhookTime, 10)
	signed, err := v.Sign(testWebhookID, testWebhookTime, payload)
	if err != nil || signed != testWebhookSignature {
		t.Fatalf("signature vector: %q, %v", signed, err)
	}
	for _, format := range []string{testWebhookSecret, strings.TrimPrefix(testWebhookSecret, "whsec_")} {
		headers := http.Header{"Svix-Id": {testWebhookID}, "Svix-Timestamp": {ts}, "Svix-Signature": {"v0,ignored v1 v1,wrong " + testWebhookSignature + " v1,wrong"}}
		if err := VerifyWebhookSignature(payload, headers, format, WithWebhookClock(v.clock)); err != nil {
			t.Fatal(err)
		}
		c, err := New("example-key")
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Webhooks.Verify(payload, headers, format, WithWebhookClock(v.clock)); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name, id, timestamp, signature string
		payload                        []byte
		want                           error
	}{
		{"missing-id", "", ts, signed, payload, ErrMissingWebhookHeaders},
		{"missing-timestamp", testWebhookID, "", signed, payload, ErrMissingWebhookHeaders},
		{"missing-signature", testWebhookID, ts, "  ", payload, ErrMissingWebhookHeaders},
		{"tampered-id", "example-other", ts, signed, payload, ErrWebhookSignatureMismatch},
		{"tampered-payload", testWebhookID, ts, signed, append([]byte(" "), payload...), ErrWebhookSignatureMismatch},
		{"tampered-timestamp", testWebhookID, "1700000001", signed, payload, ErrWebhookSignatureMismatch},
		{"tampered-signature", testWebhookID, ts, "v1," + strings.Repeat("x", 44), payload, ErrWebhookSignatureMismatch},
		{"old", testWebhookID, "1699999699", signed, payload, ErrWebhookTimestampTooOld},
		{"future", testWebhookID, "1700000301", signed, payload, ErrWebhookTimestampTooNew},
		{"float", testWebhookID, ts + ".0", signed, payload, ErrInvalidWebhookTimestamp},
		{"signed", testWebhookID, "+" + ts, signed, payload, ErrInvalidWebhookTimestamp},
		{"negative", testWebhookID, "-" + ts, signed, payload, ErrInvalidWebhookTimestamp},
		{"spaces", testWebhookID, ts + " ", signed, payload, ErrInvalidWebhookTimestamp},
		{"overflow", testWebhookID, "9223372036854775808", signed, payload, ErrInvalidWebhookTimestamp},
		{"other-version", testWebhookID, ts, "v2," + strings.TrimPrefix(signed, "v1,"), payload, ErrWebhookSignatureMismatch},
		{"malformed", testWebhookID, ts, "v1 v1, v1,! v2", payload, ErrWebhookSignatureMismatch},
		{"at-cap", testWebhookID, ts, strings.Repeat("v2,ignore ", MaxWebhookSignatures-1) + signed, payload, nil},
		{"over-cap", testWebhookID, ts, signed + " " + strings.Repeat("v2,ignore ", MaxWebhookSignatures), payload, ErrWebhookSignatureMismatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := v.VerifyValues(tc.payload, tc.id, tc.timestamp, tc.signature)
			if !errors.Is(err, tc.want) || tc.want != nil && !errors.Is(err, ErrWebhookVerification) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
	for _, timestamp := range []int64{testWebhookTime - 300, testWebhookTime + 300} {
		signature, err := v.Sign(testWebhookID, timestamp, payload)
		if err != nil {
			t.Fatal(err)
		}
		if err := v.VerifyValues(payload, testWebhookID, strconv.FormatInt(timestamp, 10), signature); err != nil {
			t.Fatalf("tolerance boundary: %v", err)
		}
	}
}

func TestWebhookHeaders(t *testing.T) {
	v := testVerifier(t)
	payload := []byte(`{"type":"email.sent"}`)
	headers := map[string]string{"SVIX-ID": testWebhookID, "Svix-Timestamp": strconv.Itoa(testWebhookTime), "svix-signature": testWebhookSignature}
	if err := v.VerifyMap(payload, headers); err != nil {
		t.Fatal(err)
	}
	headers["svix-id"] = testWebhookID
	if err := v.VerifyMap(payload, headers); !errors.Is(err, ErrDuplicateWebhookHeaders) {
		t.Fatalf("duplicate mixed-case map keys: %v", err)
	}
	for _, name := range []string{"Svix-Id", "Svix-Timestamp", "Svix-Signature"} {
		headers := http.Header{"Svix-Id": {testWebhookID}, "Svix-Timestamp": {strconv.Itoa(testWebhookTime)}, "Svix-Signature": {testWebhookSignature}}
		headers[name] = append(headers[name], headers[name][0])
		if err := v.Verify(payload, headers); !errors.Is(err, ErrDuplicateWebhookHeaders) {
			t.Fatalf("duplicate %s: %v", name, err)
		}
	}
}

func TestWebhookSecretAndExtremeClock(t *testing.T) {
	for _, secret := range []string{"", "whsec_", "whsec_!", "YR==", "YQ==\n", "YQ== ", "YQ"} {
		if _, err := NewWebhookVerifier(secret); !errors.Is(err, ErrInvalidWebhookSecret) || !errors.Is(err, ErrWebhookVerification) {
			t.Errorf("secret %q: %v", secret, err)
		}
	}
	if _, err := NewWebhookVerifier(testWebhookSecret, WithWebhookTolerance(-1)); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("negative tolerance: %v", err)
	}
	for _, tc := range []struct {
		now, timestamp int64
		want           error
	}{
		{math.MaxInt64, math.MaxInt64, nil},
		{math.MaxInt64, math.MaxInt64 - 301, ErrWebhookTimestampTooOld},
		{math.MinInt64, math.MaxInt64, ErrWebhookTimestampTooNew},
		{-100, 10, nil},
	} {
		v, err := NewWebhookVerifier(testWebhookSecret, WithWebhookClock(func() time.Time { return time.Unix(tc.now, 0) }))
		if err != nil {
			t.Fatal(err)
		}
		signature, err := v.Sign(testWebhookID, tc.timestamp, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := v.VerifyValues(nil, testWebhookID, strconv.FormatInt(tc.timestamp, 10), signature); !errors.Is(err, tc.want) {
			t.Fatalf("now %d timestamp %d: got %v, want %v", tc.now, tc.timestamp, err, tc.want)
		}
	}
}

func testVerifier(t testing.TB) *WebhookVerifier {
	t.Helper()
	v, err := NewWebhookVerifier(testWebhookSecret, WithWebhookClock(func() time.Time { return time.Unix(testWebhookTime, 0) }))
	if err != nil {
		t.Fatal(err)
	}
	return v
}
