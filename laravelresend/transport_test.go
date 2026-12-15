package laravelresend

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	resend "github.com/bowerbird-si/laravel-go-resend"
	"go.laravel.com/mail"
)

func TestTransportRemoteAttachmentsAndBypassedHeaders(t *testing.T) {
	var got resend.SendEmailRequest
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"em_example"}`)
	}))
	defer endpoint.Close()
	client, err := resend.New("example-api-key", resend.WithBaseURL(endpoint.URL))
	if err != nil {
		t.Fatal(err)
	}
	email := &mail.Email{
		From: mail.Addr("sender@example.com"),
		To:   []mail.Address{mail.Addr("copy@example.com"), mail.Addr("recipient@example.com")},
		CC:   []mail.Address{mail.Addr("copy@example.com")},
		Headers: map[string]string{
			"fRoM": "ignore", "to": "ignore", "CC": "ignore", "Bcc": "ignore", "SuBjEcT": "ignore",
			"Content-Type": "ignore", "Sender": "ignore", "RePlY-tO": "ignore", "X-Example": "value", "x-resend-email-id": "previous-attempt",
		},
		Tags:        map[string]string{"z": "last", "a": "first"},
		Attachments: []mail.Attachment{mail.AttachURL("https://assets.example.test/file.txt").WithMime("text/plain")},
	}
	if err := NewTransport(client).Send(t.Context(), email); err != nil {
		t.Fatal(err)
	}
	if len(got.Headers) != 1 || got.Headers["X-Example"] != "value" {
		t.Errorf("custom headers = %v", got.Headers)
	}
	if email.Headers[emailIDHeader] != "em_example" || email.Headers["x-resend-email-id"] != "" {
		t.Errorf("response ID headers = %v", email.Headers)
	}
	if len(got.To) != 1 || got.To[0] != "recipient@example.com" {
		t.Errorf("primary recipients = %v", got.To)
	}
	if len(got.Tags) != 2 || got.Tags[0].Name != "a" || got.Tags[1].Name != "z" {
		t.Errorf("tags = %v", got.Tags)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].Path != "https://assets.example.test/file.txt" ||
		got.Attachments[0].Filename != "file.txt" || got.Attachments[0].Content != "" {
		t.Errorf("attachments = %v", got.Attachments)
	}
}

func TestTransportRejectsMissingIDAndErrorResponses(t *testing.T) {
	for _, tc := range []struct {
		body    string
		status  int
		message string
	}{
		{`{}`, 0, "Unknown error"},
		{`{"id":"","message":"Example rejection"}`, 0, "Example rejection"},
		{`{"id":"em_example","statusCode":422,"message":"Example rejection"}`, 422, "Example rejection"},
		{`{"id":"em_example","statusCode":"422","message":"Rejected example-api-key"}`, 422, "Rejected [REDACTED]"},
		{`{"id":"em_example","error":"Example rejection"}`, 0, "Unknown error"},
		{`{"id":"example\r\nvalue"}`, 0, "Unknown error"},
		{`{"id":"example\u0000value"}`, 0, "Unknown error"},
		{`{"id":"example\u0085value"}`, 0, "Unknown error"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			client, err := resend.New("example-api-key", resend.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			email := &mail.Email{
				From: mail.Addr("sender@example.com"), To: []mail.Address{mail.Addr("recipient@example.com")},
				Headers: map[string]string{"x-resend-email-id": "previous-attempt"},
			}
			var rejection *mail.RejectedError
			err = NewTransport(client).Send(t.Context(), email)
			if !errors.As(err, &rejection) || !errors.Is(err, resend.ErrAPI) ||
				rejection.Status != tc.status || !strings.Contains(err.Error(), tc.message) ||
				len(email.Headers) != 1 || email.Headers["x-resend-email-id"] != "previous-attempt" {
				t.Errorf("error = %v, response headers = %v", err, email.Headers)
			}
		})
	}
}

func TestTransportAttachmentBudget(t *testing.T) {
	// Both attachments fit individually and exceed the combined budget by one byte.
	data := make([]byte, mail.AttachmentLimit/2+1)
	_, err := emailAttachments(t.Context(), []mail.Attachment{
		mail.AttachData(data, "example.bin"),
		mail.AttachData(data[:len(data)-1], "another.bin"),
	})
	if !errors.Is(err, resend.ErrAttachmentTooLarge) {
		t.Fatalf("attachment error = %v", err)
	}
}

func TestTransportRejectsCollidingHeaders(t *testing.T) {
	client, err := resend.New("example-key", resend.WithBaseURL("http://unused.example.test"))
	if err != nil {
		t.Fatal(err)
	}
	email := &mail.Email{Headers: map[string]string{"X-Custom": "a", "x-custom": "b"}}
	var rejection *mail.RejectedError
	err = NewTransport(client).Send(t.Context(), email)
	if !errors.As(err, &rejection) || !errors.Is(err, resend.ErrHeaderInjection) {
		t.Fatalf("case-colliding headers: %v", err)
	}
}

func TestTransportRejectsInvalidCalendarUTF8(t *testing.T) {
	_, err := emailAttachments(t.Context(), []mail.Attachment{
		mail.AttachData([]byte{0xff}, "invite.ics").WithMime("text/calendar"),
	})
	if !errors.Is(err, resend.ErrInvalidAttachment) {
		t.Fatalf("calendar UTF-8: %v", err)
	}
}

func TestTransportRejectsFloatEncodedStatusCodes(t *testing.T) {
	for _, body := range []string{
		`{"id":"em_1","statusCode":422.0,"message":"Invalid field"}`,
		`{"id":"em_1","statusCode":"422.0","message":"Invalid field"}`,
	} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			client, err := resend.New("example-key", resend.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			email := &mail.Email{From: mail.Addr("sender@example.com"), To: []mail.Address{mail.Addr("to@example.com")}}
			var rejection *mail.RejectedError
			err = NewTransport(client).Send(t.Context(), email)
			if !errors.As(err, &rejection) || rejection.Status != 422 {
				t.Fatalf("float statusCode: %v", err)
			}
			if _, ok := email.Headers["X-Resend-Email-ID"]; ok {
				t.Fatal("rejected send mutated X-Resend-Email-ID")
			}
		})
	}
}
