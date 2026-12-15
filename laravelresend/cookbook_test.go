package laravelresend_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	resend "github.com/bowerbird-si/laravel-go-resend"
	"github.com/bowerbird-si/laravel-go-resend/laravelresend"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
)

func TestCookbookRecipes(t *testing.T) {
	t.Run("transactional email with attachment, tags, and idempotency key", func(t *testing.T) {
		var gotIdempotency string
		var gotBody map[string]any
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotIdempotency = r.Header.Get("Idempotency-Key")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":"em_inv_42"}`)
		}))
		defer api.Close()

		app := laraveltest.New(t, laravel.Options{
			Packages: []laravel.Package{
				laravelresend.New(func(cfg *laravelresend.Config) {
					cfg.APIKey = "re_test_key"
					cfg.BaseURL = api.URL
				}),
			},
		})

		invoiceID := "inv-42"
		err := mail.Use("resend").Send(app.Context(), mail.Message{
			From:    mail.Addr("billing@example.com"),
			To:      []mail.Address{mail.Addr("customer@example.com")},
			Subject: "Invoice " + invoiceID,
			HTML:    "<p>Your invoice is attached.</p>",
			Text:    "Your invoice is attached.",
			Headers: map[string]string{
				"X-Entity-Ref-ID":        invoiceID,
				"Resend-Idempotency-Key": "invoice/" + invoiceID,
			},
			Tags: map[string]string{
				"category": "billing",
			},
			Attachments: []mail.Attachment{
				mail.AttachData([]byte("%PDF-1.4"), "invoice-"+invoiceID+".pdf").WithMime("application/pdf"),
			},
		})
		if err != nil {
			t.Fatalf("Send: %v", err)
		}
		if gotIdempotency != "invoice/inv-42" {
			t.Fatalf("Idempotency-Key = %q, want invoice/inv-42", gotIdempotency)
		}
		if gotBody["subject"] != "Invoice inv-42" {
			t.Fatalf("subject = %v, want Invoice inv-42", gotBody["subject"])
		}
	})

	t.Run("batch send with permissive validation and core account provisioning", func(t *testing.T) {
		var gotValidation string
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/emails/batch":
				gotValidation = r.Header.Get("X-Batch-Validation")
				_, _ = io.WriteString(w, `{"data":[{"id":"em_1"},{"id":"em_2"}]}`)
			case "/domains":
				_, _ = io.WriteString(w, `{"id":"dom_1"}`)
			case "/contacts":
				_, _ = io.WriteString(w, `{"id":"ct_1"}`)
			default:
				http.NotFound(w, r)
			}
		}))
		defer api.Close()

		client, err := resend.New("re_test_key", resend.WithBaseURL(api.URL))
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		batch, err := client.Batch.Send(context.Background(), []resend.SendEmailRequest{
			{From: "digest@example.com", To: []string{"one@example.com"}, Subject: "Weekly digest", Text: "Summary."},
			{From: "digest@example.com", To: []string{"two@example.com"}, Subject: "Weekly digest", Text: "Summary."},
		}, resend.BatchOptions{
			IdempotencyKey:  "weekly-digest/2026-w50",
			BatchValidation: "permissive",
		})
		if err != nil {
			t.Fatalf("Batch.Send: %v", err)
		}
		if gotValidation != "permissive" || len(batch.Data) != 2 {
			t.Fatalf("batch validation=%q count=%d", gotValidation, len(batch.Data))
		}

		domain, err := client.Domains.Create(context.Background(), resend.Resource{"name": "mail.example.com", "region": "eu-west-1"})
		if err != nil || domain.ID != "dom_1" {
			t.Fatalf("Domains.Create: %v, %v", domain, err)
		}
		contact, err := client.Contacts.Create(context.Background(), resend.Resource{"email": "subscriber@example.com", "first_name": "Jane"})
		if err != nil || contact.ID != "ct_1" {
			t.Fatalf("Contacts.Create: %v, %v", contact, err)
		}
	})

	t.Run("offline mail and signed webhook verification", func(t *testing.T) {
		now := time.Unix(1750000000, 0)
		secret := "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":"em_test_01"}`)
		}))
		defer api.Close()

		var seen sync.Map
		var delivered atomic.Int32
		app := laraveltest.New(t, laravel.Options{
			Packages: []laravel.Package{
				laravelresend.New(func(cfg *laravelresend.Config) {
					cfg.APIKey = "re_test_key"
					cfg.BaseURL = api.URL
					cfg.WebhookSecret = secret
					cfg.Clock = func() time.Time { return now }
				}),
			},
			Listeners: []laravel.Listener{
				laravel.Listen(func(ctx context.Context, ev laravelresend.EmailDelivered) error {
					if _, duplicate := seen.LoadOrStore(ev.Headers.SvixID, struct{}{}); duplicate {
						return nil
					}
					delivered.Add(1)
					return nil
				}),
			},
		})

		if err := mail.Use("resend").Send(app.Context(), mail.Message{
			From:    mail.Addr("sender@example.com"),
			To:      []mail.Address{mail.Addr("recipient@example.com")},
			Subject: "Offline test",
			Text:    "Delivered to local mock server.",
		}); err != nil {
			t.Fatalf("Send: %v", err)
		}

		verifier, err := resend.NewWebhookVerifier(secret, resend.WithWebhookClock(func() time.Time { return now }))
		if err != nil {
			t.Fatalf("NewWebhookVerifier: %v", err)
		}
		body := `{"type":"email.delivered","data":{"email_id":"em_test_01"}}`
		sig, err := verifier.Sign("msg_01", now.Unix(), []byte(body))
		if err != nil {
			t.Fatalf("Sign: %v", err)
		}

		var requests sync.WaitGroup
		for range 16 {
			requests.Go(func() {
				req := httptest.NewRequest(http.MethodPost, "/resend/webhook", strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Svix-Id", "msg_01")
				req.Header.Set("Svix-Timestamp", "1750000000")
				req.Header.Set("Svix-Signature", sig)
				app.Do(req).AssertStatus(http.StatusOK)
			})
		}
		requests.Wait()

		if got := delivered.Load(); got != 1 {
			t.Errorf("processed %d deliveries of msg_01, want 1", got)
		}
	})
}
