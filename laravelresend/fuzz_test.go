package laravelresend

import (
	"encoding/json"
	"testing"
)

func FuzzParseWebhookPayload(f *testing.F) {
	f.Add([]byte(`{"type":"email.bounced","type":"email.delivered"}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		eventType, payload, err := parseWebhookPayload(body)
		if err != nil {
			return
		}
		if !json.Valid(body) || payload == nil || payload["type"] != eventType {
			t.Fatalf("accepted invalid webhook envelope: %q", body)
		}
		if build, ok := webhookEvents[eventType]; ok {
			event := build(WebhookPayload{Payload: payload, RawPayload: body})
			if event.EventType() != eventType {
				t.Fatalf("dispatch discriminator = %q, parsed %q", event.EventType(), eventType)
			}
		}
	})
}

func TestWebhookPayloadRejectsDuplicateType(t *testing.T) {
	for _, body := range []string{
		`{"type":"email.bounced","type":"email.delivered"}`,
		`{"type":"email.bounced","ty\u0070e":"email.delivered"}`,
		`{"type":"email.delivered","type":"email.delivered"}`,
		`{"type":"email.delivered","Type":"email.bounced"}`,
	} {
		if _, _, err := parseWebhookPayload([]byte(body)); err == nil {
			t.Errorf("accepted duplicate type in %s", body)
		}
	}
	if _, _, err := parseWebhookPayload([]byte(`{"type":"email.delivered","data":{"type":"nested"}}`)); err != nil {
		t.Fatalf("nested type rejected: %v", err)
	}
}
