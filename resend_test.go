package resend

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestVersion(t *testing.T) {
	if Version == "" {
		t.Fatal("Version is empty")
	}
}

func TestCollectionCredentialRedaction(t *testing.T) {
	var keys Collection[*APIKey]
	err := json.Unmarshal([]byte(`{"Data":[{"TOKEN":"variant","token":"issued"},null,{"Token":"only-variant"}]}`), &keys)
	if err != nil || len(keys.Data) != 3 || keys.Data[0].Token() != "issued" || keys.Data[1] != nil ||
		keys.Data[2].Token() != "only-variant" {
		t.Fatalf("decode API keys: %v", err)
	}
	raw := keys.Raw["Data"].([]any)
	if len(raw) != len(keys.Data) || raw[0].(Resource)["TOKEN"] != redacted ||
		raw[0].(Resource)["token"] != redacted || raw[1] != nil || raw[2].(Resource)["Token"] != redacted {
		t.Fatal("API key collection contains invalid raw data")
	}

	var hooks Collection[*Webhook]
	err = json.Unmarshal([]byte(`{"data":[{"Signing_Secret":"variant","signing_secret":"issued"}]}`), &hooks)
	if err != nil || len(hooks.Data) != 1 || hooks.Data[0].SigningSecret() != "issued" {
		t.Fatalf("decode webhooks: %v", err)
	}
	raw = hooks.Raw["data"].([]any)
	if item := raw[0].(Resource); len(raw) != len(hooks.Data) ||
		item["Signing_Secret"] != redacted || item["signing_secret"] != redacted {
		t.Fatal("webhook collection contains invalid raw data")
	}
}

func TestCollectionRejectsAmbiguousDataAndInvalidCredentials(t *testing.T) {
	for _, tc := range []struct {
		body   string
		target any
	}{
		{`{"data":[],"Data":[{"token":"example-issued"}]}`, new(Collection[APIKey])},
		{`{"data":[{"Token":12345}]}`, new(Collection[APIKey])},
		{`{"data":[{"signing_secret":["example-issued"]}]}`, new(Collection[*Webhook])},
		{`{"token":{"value":"example-issued"}}`, new(APIKey)},
		{`{"Signing_Secret":false}`, new(Webhook)},
	} {
		err := json.Unmarshal([]byte(tc.body), tc.target)
		if err == nil {
			t.Errorf("accepted invalid %T", tc.target)
			continue
		}
		assertScrubbed(t, err.Error(), "example-issued", "12345")
	}

	var nestedKeys Collection[**APIKey]
	if err := json.Unmarshal([]byte(`{"data":[{"id":"k1","token":"example-nested-token"},null]}`), &nestedKeys); err != nil {
		t.Fatalf("nested pointer APIKey collection: %v", err)
	}
	assertScrubbed(t, fmt.Sprintf("%v %#v", nestedKeys.Raw, nestedKeys.Raw), "example-nested-token")
	if len(nestedKeys.Data) != 2 || nestedKeys.Data[0] == nil || *nestedKeys.Data[0] == nil || (*nestedKeys.Data[0]).Token() != "example-nested-token" {
		t.Fatalf("nested APIKey data: %#v", nestedKeys.Data)
	}

	var nestedWebhooks Collection[**Webhook]
	if err := json.Unmarshal([]byte(`{"data":[{"id":"w1","signing_secret":"whsec_nested_secret"}]}`), &nestedWebhooks); err != nil {
		t.Fatalf("nested pointer Webhook collection: %v", err)
	}
	assertScrubbed(t, fmt.Sprintf("%v %#v", nestedWebhooks.Raw, nestedWebhooks.Raw), "whsec_nested_secret")
}
