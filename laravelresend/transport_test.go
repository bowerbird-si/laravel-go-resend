package laravelresend

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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
			"Content-Type": "ignore", "Sender": "ignore", "RePlY-tO": "ignore", "X-Example": "value",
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
	for _, body := range []string{`{}`, `{"id":"","message":"Example rejection"}`,
		`{"id":"em_example","statusCode":422}`, `{"id":"em_example","error":"Example rejection"}`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			client, err := resend.New("example-api-key", resend.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			email := &mail.Email{From: mail.Addr("sender@example.com"), To: []mail.Address{mail.Addr("recipient@example.com")}}
			var rejection *mail.RejectedError
			err = NewTransport(client).Send(t.Context(), email)
			if !errors.As(err, &rejection) || !errors.Is(err, resend.ErrAPI) || email.Headers != nil {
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
