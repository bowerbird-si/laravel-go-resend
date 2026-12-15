package laravelresend

import (
	"encoding/json"
	"testing"
)

func FuzzParseWebhookPayload(f *testing.F) {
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
