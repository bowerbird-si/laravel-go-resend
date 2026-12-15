package resend

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func FuzzWebhookVerify(f *testing.F) {
	f.Fuzz(func(t *testing.T, secret, id, timestamp, signature string, payload []byte) {
		v, err := NewWebhookVerifier(secret, WithWebhookClock(func() time.Time { return time.Unix(testWebhookTime, 0) }))
		if err != nil {
			if !errors.Is(err, ErrInvalidWebhookSecret) {
				t.Fatal(err)
			}
			return
		}
		if err := v.VerifyValues(payload, id, timestamp, signature); err != nil && !errors.Is(err, ErrWebhookVerification) {
			t.Fatalf("unclassified verification error: %v", err)
		}
		if strings.TrimSpace(id) != "" {
			signed, err := v.Sign(id, testWebhookTime, payload)
			if err != nil {
				t.Fatal(err)
			}
			if err := v.VerifyValues(payload, id, "1700000000", signed); err != nil {
				t.Fatalf("did not verify signed payload: %v", err)
			}
		}
	})
}

func FuzzParseErrorResponse(f *testing.F) {
	f.Fuzz(func(t *testing.T, status int, contentType string, body []byte) {
		const key = "example-secret-value"
		err := parseErrorResponse(status, contentType, body, key)
		if err == nil {
			return
		}
		assertScrubbed(t, err.Error(), key)
		var unreadable *UnserializableResponseError
		if errors.As(err, &unreadable) && len(unreadable.BodySnippet) > 200 {
			t.Fatal("body snippet exceeded cap")
		}
	})
}

func FuzzValidateEmailRequest(f *testing.F) {
	f.Fuzz(func(t *testing.T, recipient, headerName, subject, filename, content, mediaType, path string) {
		input := SendEmailRequest{
			To: []string{recipient}, Subject: subject, Headers: map[string]string{headerName: "example"},
			Attachments: []Attachment{{Filename: filename, Content: content, ContentType: mediaType, Path: path}},
		}
		budget := attachmentBudget{raw: 1024, wire: 1024}
		body, err := prepareEmail(input, &budget, "example-key")
		if err == nil {
			if !validFilename(filename) || hasHeaderControls(recipient) || hasHeaderControls(subject) || !validHeaderToken(headerName) {
				t.Fatal("unsafe email metadata was accepted")
			}
			if body == nil || budget.raw < 0 || budget.wire < 0 {
				t.Fatal("invalid prepared body or budget")
			}
		}
	})
}
