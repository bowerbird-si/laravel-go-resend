package resend

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestServiceQueries(t *testing.T) {
	routes := make(chan *url.URL, 16)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		routes <- r.URL
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"has_more":true,"future":9007199254740993}`)
	}))
	defer server.Close()
	c, err := New("example-key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	check := func(path string, query url.Values, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		select {
		case uri := <-routes:
			if uri.Path != path || !reflect.DeepEqual(uri.Query(), query) {
				t.Errorf("got %v, want %s?%s", uri, path, query.Encode())
			}
		default:
			t.Fatal("missing request")
		}
	}
	ctx := t.Context()
	opt := ListOptions{Limit: 2, After: "cursor", Before: "previous", Status: "active", Origin: "api", Query: Resource{"unknown": true}}
	_, err = c.Logs.List(ctx, opt)
	check("/logs", url.Values{"limit": {"2"}, "after": {"cursor"}, "before": {"previous"}, "status": {"active"}, "origin": {"api"}}, err)

	contacts, err := c.Contacts.List(ctx, ListOptions{SegmentID: "example-segment", Limit: 5, Query: Resource{"unknown": "ignored"}})
	check("/segments/example-segment/contacts", url.Values{"limit": {"5"}}, err)
	if number, ok := contacts.Raw.Number("future"); !contacts.HasMore || !ok || string(number) != "9007199254740993" {
		t.Fatalf("list metadata was lost: %+v", contacts)
	}

	_, err = c.Emails.Receiving.List(ctx, ListOptions{Query: Resource{
		"to": []string{"one@example.test", "two@example.test"}, "status": false,
		"start_date": "2026-01-01", "end_date": "2026-02-01", "unknown": "ignored",
	}})
	check("/emails/receiving", url.Values{"to": {"one@example.test,two@example.test"}, "status": {"false"}, "start_date": {"2026-01-01"}, "end_date": {"2026-02-01"}}, err)

	_, err = c.Broadcasts.Recipients(ctx, "example-broadcast", ListOptions{Query: Resource{"type": "bounced", "email": "one+tag@example.test", "bounce_type": "permanent", "unknown": "ignored"}})
	check("/broadcasts/example-broadcast/recipients", url.Values{"type": {"bounced"}, "email": {"one+tag@example.test"}, "bounce_type": {"permanent"}}, err)

	_, err = c.Inboxes.Threads.List(ctx, "example-inbox", ListOptions{Query: Resource{"folders": []string{"inbox", "archive"}, "labels": []string{"example-a", "example-b"}, "read": false, "query": "ignored"}})
	check("/inboxes/example-inbox/threads", url.Values{"folders": {"inbox,archive"}, "labels": {"example-a,example-b"}, "read": {"false"}}, err)

	_, err = c.Inboxes.Threads.Search(ctx, "example-inbox", ListOptions{Query: Resource{
		"query": "example", "from": "sender@example.test", "to": []string{"one@example.test", "two@example.test"},
		"cc": "copy@example.test", "bcc": "hidden@example.test", "has_attachment": true, "read": false,
		"start_date": "2026-01-01", "end_date": "2026-02-01", "folders": []string{"inbox"}, "labels": []string{"example"}, "unknown": "ignored",
	}})
	check("/inboxes/example-inbox/threads/search", url.Values{
		"query": {"example"}, "from": {"sender@example.test"}, "to": {"one@example.test,two@example.test"},
		"cc": {"copy@example.test"}, "bcc": {"hidden@example.test"}, "has_attachment": {"true"}, "read": {"false"},
		"start_date": {"2026-01-01"}, "end_date": {"2026-02-01"}, "folders": {"inbox"}, "labels": {"example"},
	}, err)
	_, err = c.Webhooks.Events.List(ctx, "example-webhook", opt)
	check("/webhooks/example-webhook/events", url.Values{"limit": {"2"}, "after": {"cursor"}}, err)
	_, err = c.Webhooks.Events.Attempts.List(ctx, "example-webhook", "example-event", opt)
	check("/webhooks/example-webhook/events/example-event/attempts", url.Values{"limit": {"2"}, "after": {"cursor"}}, err)

	metrics, err := c.Emails.Metrics(ctx, ListOptions{Limit: 5, Query: Resource{
		"metrics": []string{"sent", "open_rate"}, "dimensions": []string{"period", "email"}, "email_id": []string{"example-a", "example-b"},
		"domain_id": []string{"example-domain"}, "start_date": "2026-01-01", "end_date": "2026-02-01", "timezone": "UTC", "granularity": "weekly",
	}})
	check("/emails/metrics", url.Values{
		"metrics": {"sent,open_rate"}, "dimensions": {"period,email"}, "email_id": {"example-a,example-b"}, "domain_id": {"example-domain"},
		"start_date": {"2026-01-01"}, "end_date": {"2026-02-01"}, "timezone": {"UTC"}, "granularity": {"weekly"},
	}, err)
	if _, ok := metrics["data"].([]any); !ok {
		t.Fatalf("metrics should preserve its data dimension: %v", metrics)
	}
	for _, fields := range []Resource{
		{"dimensions": []string{"email", "broadcast"}},
		{"dimensions": []string{"email"}, "broadcast_id": []string{"example"}},
		{"email_id": []string{"example"}, "broadcast_id": []string{"example"}},
	} {
		if _, err := c.Emails.Metrics(ctx, ListOptions{Query: fields}); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("conflicting metrics fields: %v", err)
		}
	}
}
