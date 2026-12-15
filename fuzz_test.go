package resend

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode"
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
		err := parseResponse(status, contentType, body, key, false)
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

func FuzzCredentialCollection(f *testing.F) {
	f.Add([]byte(`{"Data":[{"TOKEN":"issued","Signing_Secret":"secret"},null]}`))
	f.Add([]byte(`{"data":[],"Data":[{"token":"issued"}]}`))
	f.Add([]byte(`{"data":[{"token":true,"signing_secret":[]}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var keys Collection[*APIKey]
		if json.Unmarshal(data, &keys) == nil {
			checkCollectionRedaction(t, keys.Raw, "token")
		}
		var hooks Collection[*Webhook]
		if json.Unmarshal(data, &hooks) == nil {
			checkCollectionRedaction(t, hooks.Raw, "signing_secret")
		}
	})
}

func checkCollectionRedaction(t *testing.T, raw Resource, credential string) {
	t.Helper()
	for key, value := range raw {
		if !strings.EqualFold(key, "data") || value == nil {
			continue
		}
		for _, item := range value.([]any) {
			fields, _ := item.(Resource)
			for name, value := range fields {
				if strings.EqualFold(name, credential) && value != redacted {
					t.Fatal("unredacted credential in collection")
				}
			}
		}
	}
}

func FuzzNormalizeBaseURL(f *testing.F) {
	f.Add("example.test/api")
	f.Add("http://user@example.test/api")
	f.Add("https://example.test/%00")
	f.Fuzz(func(t *testing.T, input string) {
		normalized, err := normalizeBaseURL(input)
		if err != nil {
			if !errors.Is(err, ErrInvalidBaseURL) {
				t.Fatal(err)
			}
			return
		}
		parsed, err := url.Parse(normalized)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" ||
			parsed.User != nil || strings.ContainsAny(normalized, "?#") || strings.ContainsFunc(parsed.Path, unicode.IsControl) ||
			!strings.HasSuffix(normalized, "/") {
			t.Fatal("accepted unsafe base URL")
		}
	})
}
