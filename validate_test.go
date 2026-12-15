package resend

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmailValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("unsafe email reached HTTP server")
	}))
	defer server.Close()
	c, err := New("example-key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, invalid := range []string{"a\rb", "a\nb", "a\x00b"} {
		cases := map[string]SendEmailRequest{
			"from": {From: invalid}, "to": {To: []string{invalid}},
			"cc": {CC: []string{invalid}}, "bcc": {BCC: []string{invalid}},
			"reply_to": {ReplyTo: []string{invalid}}, "subject": {Subject: invalid},
			"scheduled_at": {ScheduledAt: invalid}, "topic_id": {TopicID: invalid},
			"header_name":  {Headers: map[string]string{invalid: "example"}},
			"header_value": {Headers: map[string]string{"X-Example": invalid}},
			"tag_name":     {Tags: []Tag{{Name: invalid}}},
			"tag_value":    {Tags: []Tag{{Value: invalid}}},
			"extra":        {Extra: Resource{"reply_to": invalid}},
		}
		for name, payload := range cases {
			if _, err := c.Emails.Send(ctx, payload); !errors.Is(err, ErrHeaderInjection) {
				t.Errorf("%s/%q: %v", name, invalid, err)
			}
		}
		if _, err := c.Emails.Send(ctx, SendEmailRequest{}, RequestOptions{IdempotencyKey: invalid}); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("idempotency key %q: %v", invalid, err)
		}
		if _, err := c.Batch.Send(ctx, nil, BatchOptions{BatchValidation: invalid}); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("batch validation %q: %v", invalid, err)
		}
		if _, err := c.Batch.Create(ctx, []SendEmailRequest{{}, {Subject: invalid}}); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("second batch email %q: %v", invalid, err)
		}
		if _, err := c.Inboxes.Threads.Emails.Reply(ctx, "inbox", "thread", "email", Resource{"headers": map[string]string{"X-Example": invalid}}); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("reply headers %q: %v", invalid, err)
		}
	}
	for _, name := range []string{"", " ", "Example:Name", "Example Name", "Example\tName", "Exampleé"} {
		if _, err := c.Emails.Send(ctx, SendEmailRequest{Headers: map[string]string{name: "example"}}); !errors.Is(err, ErrHeaderInjection) {
			t.Errorf("invalid header name %q: %v", name, err)
		}
	}
}

func TestAttachments(t *testing.T) {
	cases := []struct {
		name string
		att  Attachment
		want error
	}{
		{"missing-name", Attachment{}, ErrInvalidAttachment},
		{"traversal", Attachment{Filename: "../example.txt"}, ErrInvalidAttachment},
		{"slash", Attachment{Filename: "example/a.txt"}, ErrInvalidAttachment},
		{"backslash", Attachment{Filename: "example\\a.txt"}, ErrInvalidAttachment},
		{"injection", Attachment{Filename: "example\r\n.txt"}, ErrInvalidAttachment},
		{"invalid-type", Attachment{Filename: "example", ContentType: "something"}, ErrInvalidAttachment},
		{"type-injection", Attachment{Filename: "example", ContentType: "text/plain; name=\"a\x00\""}, ErrInvalidAttachment},
		{"id-bracket", Attachment{Filename: "example", ContentID: "<example>"}, ErrInvalidAttachment},
		{"id-whitespace", Attachment{Filename: "example", ContentID: "example foo"}, ErrInvalidAttachment},
		{"url-cleartext", Attachment{Filename: "example", Path: "http://example.test/a"}, ErrInvalidAttachment},
		{"url-file", Attachment{Filename: "example", Path: "file:///example"}, ErrInvalidAttachment},
		{"url-credentials", Attachment{Filename: "example", Path: "https://user@example.test/a"}, ErrInvalidAttachment},
		{"url-control", Attachment{Filename: "example", Path: "https://example.test/%0a"}, ErrInvalidAttachment},
		{"url-no-host", Attachment{Filename: "example", Path: "https:///a"}, ErrInvalidAttachment},
		{"encoded-control", Attachment{Filename: "example", Content: "YQ==\x00"}, ErrInvalidAttachment},
		{"invalid-base64", Attachment{Filename: "example", Content: "x!!!"}, ErrInvalidAttachment},
		{"noncanonical-base64", Attachment{Filename: "example", Content: "YR=="}, ErrInvalidAttachment},
		{"oversize-raw", Attachment{Filename: "example", ContentBytes: []byte("1234567")}, ErrAttachmentTooLarge},
		{"oversize-base64", Attachment{Filename: "example", Content: "MTIzNDU2Nw=="}, ErrAttachmentTooLarge},
		{"base64", Attachment{Filename: "example", Content: "MTIzNDU2"}, nil},
		{"raw", Attachment{Filename: "example", ContentBytes: []byte("123456")}, nil},
		{"remote", Attachment{Filename: "example", Path: "https://example.test/a?q=1"}, nil},
		{"calendar", Attachment{Filename: "invite.ics", ContentType: "text/calendar; charset=utf-8", Content: "A\r\nB"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			budget := attachmentBudget{raw: 8, wire: 8}
			got, err := prepareAttachment(tc.att, &budget)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.name == "raw" && (got.Content != "MTIzNDU2" || got.ContentBytes != nil || budget.raw != 2 || budget.wire != 0) {
				t.Fatalf("incorrect encoding or budget: %+v %+v", got, budget)
			}
		})
	}
}

func TestEmailPayloadAndBatchBudget(t *testing.T) {
	bodies := make(chan string, 6)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		bodies <- string(data)
		if r.URL.Path == "/emails/batch" && (r.Header.Get("Idempotency-Key") != "example-retry" || r.Header.Get("X-Batch-Validation") != "permissive") {
			t.Error("missing batch options")
		}
		if r.URL.Path == "/inboxes/inbox/drafts/draft/send" && r.Header.Get("Idempotency-Key") != "example-draft" {
			t.Error("missing draft idempotency key")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()
	c, err := New("example-key", WithBaseURL(server.URL), WithMaxAttachmentBytes(50))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	message := SendEmailRequest{Extra: Resource{"future": true, "to": "recipient@example.test"}, Headers: map[string]string{"X-Example": "accepted"}, Attachments: []Attachment{
		{Filename: "example", ContentBytes: []byte("123456")},
	}}
	if _, err := c.Emails.Send(ctx, message); err != nil {
		t.Fatal(err)
	}
	var encoded struct {
		To          string
		Future      bool
		Attachments []Attachment
	}
	if err := json.Unmarshal([]byte(<-bodies), &encoded); err != nil || encoded.To != "recipient@example.test" || !encoded.Future || encoded.Attachments[0].Content != "MTIzNDU2" {
		t.Fatalf("email payload: %+v %v", encoded, err)
	}
	if _, err := c.Batch.Send(ctx, []SendEmailRequest{message, message}); !errors.Is(err, ErrAttachmentTooLarge) {
		t.Fatalf("batch attachment cap: %v", err)
	}
	if _, err := c.Batch.Send(ctx, nil, BatchOptions{IdempotencyKey: "example-retry", BatchValidation: "permissive"}); err != nil {
		t.Fatal(err)
	}
	if body := <-bodies; body != "{}" {
		t.Fatalf("empty batch should be an object, got %s", body)
	}
	if _, err := c.Contacts.Topics.Update(ctx, "ct_1", nil); err != nil {
		t.Fatal(err)
	}
	if body := <-bodies; body != "{}" {
		t.Fatalf("empty contact topics update should be an object, got %s", body)
	}
	if _, err := c.Emails.Cancel(ctx, "example"); err != nil {
		t.Fatal(err)
	}
	if body := <-bodies; body != "{}" {
		t.Fatalf("empty mutation should be an object, got %s", body)
	}
	if _, err := c.Domains.Verify(ctx, "example", Resource{"scope": "receiving"}); err != nil {
		t.Fatal(err)
	}
	if body := <-bodies; body != `{"scope":"receiving"}` {
		t.Fatalf("domain scope: %s", body)
	}
	if _, err := c.Inboxes.Drafts.Send(ctx, "inbox", "draft", nil, RequestOptions{IdempotencyKey: "example-draft"}); err != nil {
		t.Fatal(err)
	}
	if body := <-bodies; body != "{}" {
		t.Fatalf("draft send payload: %s", body)
	}
}

func TestResourceIDAndXORValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("invalid argument reached HTTP server")
	}))
	defer server.Close()
	c, err := New("example-key", WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, id := range []string{"", " ", ".", "a..b", "a/b", "a\\b", "a?b", "a#b", "a%2fb", "a\rb", "a\nb", "a\x00b", "a\tb"} {
		_, a := c.Domains.Claims.Get(ctx, id)
		_, b := c.Domains.Claims.Verify(ctx, id)
		_, d := c.Domains.Forge.Enable(ctx, id)

		_, f := c.Contacts.Get(ctx, id)
		_, g := c.Suppressions.Remove(ctx, id)
		_, h := c.Inboxes.Threads.Emails.Get(ctx, "example", "example", id)
		_, i := c.Inboxes.Path(id)
		for index, err := range []error{a, b, d, f, g, h, i} {
			if !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("endpoint %d, ID %q: %v", index, id, err)
			}
		}
		if id != "" {
			if _, err := c.Contacts.List(ctx, ListOptions{SegmentID: id}); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("segment ID %q: %v", id, err)
			}
		}
	}
	if actual, err := c.Inboxes.Path("inbox+tag@example.test"); err != nil || actual != "inboxes/inbox%2Btag%40example.test" {
		t.Fatalf("inbox path: %q, %v", actual, err)
	}
	for _, fields := range []Resource{nil, {"email": " ", "contact_id": " "}, {"email": "sample@example.test", "contact_id": "example"}} {
		if _, err := c.Events.Send(ctx, fields); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("event send XOR: %v", err)
		}
	}
	for _, fields := range []Resource{nil, {"emails": []string{"sample@example.test"}, "ids": []string{"example"}}} {
		if _, err := c.Suppressions.Batch.Remove(ctx, fields); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("suppression remove XOR: %v", err)
		}
	}
}

func TestMultipartUploadLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("invalid multipart upload reached HTTP server")
	}))
	defer server.Close()
	c, err := New("example-key", WithBaseURL(server.URL), WithMaxAttachmentBytes(5))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Contacts.Imports.Create(t.Context(), Resource{"file": strings.NewReader("email\nsample@example.test")}); !errors.Is(err, ErrAttachmentTooLarge) {
		t.Fatalf("upload limit: %v", err)
	}
	for _, tc := range []struct {
		fields Resource
		limit  int64
	}{
		{Resource{}, 16},
		{Resource{"field": "x"}, 100},
		{Resource{strings.Repeat("n", 120): "x"}, 100},
		{Resource{"file": UploadFile{Filename: strings.Repeat("n", 120), Reader: strings.NewReader("")}}, 100},
		{Resource{"file": strings.NewReader(strings.Repeat("x", 512))}, 256},
	} {
		c, err := New("example-key", WithBaseURL(server.URL), WithMaxAttachmentBytes(tc.limit))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Contacts.Imports.Create(t.Context(), tc.fields); !errors.Is(err, ErrAttachmentTooLarge) {
			t.Errorf("multipart limit of %d bytes: %v", tc.limit, err)
		}
	}

}

func TestAttachmentWireBudget(t *testing.T) {
	const limit = 128
	for _, tc := range []struct {
		name  string
		input SendEmailRequest
	}{
		{"untyped content", SendEmailRequest{Extra: Resource{"attachments": []Resource{
			{"filename": "example", "content": strings.Repeat("AAAA", limit)},
		}}}},
		{"untyped extra fields", SendEmailRequest{Extra: Resource{"attachments": []any{
			map[string]any{"filename": "example", "future": strings.Repeat("a", limit)},
		}}}},
		{"calendar escapes", SendEmailRequest{Attachments: []Attachment{
			{Filename: "invite.ics", ContentType: "text/calendar", Content: strings.Repeat("<", 32)},
		}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := attachmentBudget{raw: limit, wire: limit}
			if _, err := prepareEmail(tc.input, &budget, "example-key"); !errors.Is(err, ErrAttachmentTooLarge) {
				t.Fatalf("attachment wire budget: %v", err)
			}
		})
	}
}

func TestBase64PaddingMustBeTerminal(t *testing.T) {
	content := strings.Repeat("YWFh", 255) + "YQ==" + "YWFh"
	budget := attachmentBudget{raw: 2048, wire: 2048}
	if _, err := prepareAttachment(Attachment{Filename: "example", Content: content}, &budget); !errors.Is(err, ErrInvalidAttachment) {
		t.Fatalf("internal base64 padding: %v", err)
	}
}

func TestExtraAttachmentRejectsInvalidUTF8BeforeEncoding(t *testing.T) {
	invalid := string([]byte{0xff, 0xfe})
	for _, tc := range []struct {
		name string
		val  any
	}{
		{"go string", []Resource{{"filename": "invite.ics", "content_type": "text/calendar", "content": invalid}}},
		{"raw json", json.RawMessage([]byte(`[{"filename":"invite.ics","content_type":"text/calendar","content":"` + invalid + `"}]`))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := attachmentBudget{raw: 2048, wire: 2048}
			_, err := prepareEmail(SendEmailRequest{Extra: Resource{"attachments": tc.val}}, &budget, "example-key")
			if !errors.Is(err, ErrInvalidAttachment) {
				t.Fatalf("invalid UTF-8 extra attachment: %v", err)
			}
		})
	}
}

func TestMultipartStructuredFieldBoundedBeforeAllocation(t *testing.T) {
	var buf bytes.Buffer
	_, err := multipartPayload(Resource{
		"segment_ids": []string{strings.Repeat("a", 512)},
	}).write(&buf, 128, "example-key")
	if !errors.Is(err, ErrAttachmentTooLarge) {
		t.Fatalf("oversized structured multipart field: %v", err)
	}
}
