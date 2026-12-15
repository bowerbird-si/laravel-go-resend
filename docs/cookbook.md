# Cookbook

Complete, compile-checked recipes for transactional email with attachments and idempotency keys, batch delivery, verified webhook listeners, API management, and offline testing.

All recipes below are compiled and exercised in [`laravelresend/cookbook_test.go`](../laravelresend/cookbook_test.go).

## 1. Send a transactional email with attachments, tags, and an idempotency key

**Goal:** Deliver an invoice email through Laravel for Go's `mail.Use("resend")` transport with a custom header, tags, a PDF attachment, and a retry-safe idempotency key.

**Setup:** Register `laravelresend.New()` in `laravel.Options.Packages` and set `RESEND_API_KEY`.

```go
func sendInvoice(ctx context.Context, pdfBytes []byte, invoiceID string) error {
	return mail.Use("resend").Send(ctx, mail.Message{
		From:    mail.Addr("billing" + "@" + "example.com"),
		To:      []mail.Address{mail.Addr("customer" + "@" + "example.com")},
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
			mail.AttachData(pdfBytes, "invoice-"+invoiceID+".pdf").WithMime("application/pdf"),
		},
	})
}
```

**How it works and pitfalls:**
- The transport lifts `Resend-Idempotency-Key` out of `Headers` and sends it as the HTTP `Idempotency-Key` header.
- On success, `Transport.Send` writes the provider ID to `email.Headers["X-Resend-Email-ID"]`.
- Binary attachments are base64-encoded automatically; `text/calendar` attachments keep their raw UTF-8 body so calendar invites match `resend/resend-laravel`.
- Combined attachment size is capped at `mail.AttachmentLimit` (25 MiB).

## 2. Send a batch of emails with permissive validation

**Goal:** Deliver multiple emails in one API call using `client.Batch.Send` with `permissive` batch validation and an idempotency key.

**Setup:** Construct a `*resend.Client` (or resolve one with `laravelresend.Client(ctx)`).

```go
func sendDigestBatch(ctx context.Context, client *resend.Client, recipients []string) ([]resend.Email, error) {
	messages := make([]resend.SendEmailRequest, 0, len(recipients))
	for _, recipient := range recipients {
		messages = append(messages, resend.SendEmailRequest{
			From:    "digest" + "@" + "example.com",
			To:      []string{recipient},
			Subject: "Weekly digest",
			Text:    "Here is your weekly summary.",
		})
	}

	batch, err := client.Batch.Send(ctx, messages, resend.BatchOptions{
		IdempotencyKey:  "weekly-digest/2026-w50",
		BatchValidation: "permissive",
	})
	if err != nil {
		return nil, err
	}
	return batch.Data, nil
}
```

**How it works and pitfalls:**
- When `BatchOptions.BatchValidation` is empty, `client.Batch.Send` sends `x-batch-validation: strict`, matching `resend/resend-php` v1.20.0.
- Every message in the slice is checked for header injection and attachment limits before the HTTP request is sent.

## 3. Verify webhooks and handle typed delivery events

**Goal:** Receive signed Resend webhooks at `POST /resend/webhook` and react to `email.delivered` and `email.bounced` events while deduplicating retries by `svix-id`.

**Setup:** Set `RESEND_WEBHOOK_SECRET` (for example `whsec_...`) in `.env` and register listeners in `laravel.Options.Listeners`.

```go
// Import sync for this in-memory deduplication example.
func webhookAppOptions(secret string) laravel.Options {
	var seen sync.Map
	return laravel.Options{
		Packages: []laravel.Package{
			laravelresend.New(func(cfg *laravelresend.Config) {
				cfg.WebhookSecret = secret
			}),
		},
		Listeners: []laravel.Listener{
			laravel.Listen(func(ctx context.Context, ev laravelresend.EmailDelivered) error {
				if _, duplicate := seen.LoadOrStore(ev.Headers.SvixID, struct{}{}); duplicate {
					return nil
				}
				// Record delivery.
				return nil
			}),
			laravel.Listen(func(ctx context.Context, ev laravelresend.EmailBounced) error {
				if _, duplicate := seen.LoadOrStore(ev.Headers.SvixID, struct{}{}); duplicate {
					return nil
				}
				// Record the bounce.
				return nil
			}),
		},
	}
}
```

**How it works and pitfalls:**
- The route mounts on `app.Bare(...)` so CSRF middleware does not reject external Resend POST requests.
- Requests without a valid `svix-signature` or outside `WebhookTolerance` (default 300s) fail with `403 Forbidden`.
- The in-memory map deduplicates within one process. In production, use an atomic unique constraint or a shared cache lock keyed by `ev.Headers.SvixID` so retries across workers are deduplicated.

## 4. Manage domains, contacts, and broadcasts with the core client

**Goal:** Create a sending domain, register a contact, and inspect a broadcast using the stdlib-only core client without importing Laravel for Go.

**Setup:** Import `github.com/bowerbird-si/laravel-go-resend`.

```go
func provisionAccount(ctx context.Context, client *resend.Client) (string, string, error) {
	domain, err := client.Domains.Create(ctx, resend.Resource{
		"name":   "mail.example.com",
		"region": "eu-west-1",
	})
	if err != nil {
		return "", "", err
	}

	contact, err := client.Contacts.Create(ctx, resend.Resource{
		"email":      "subscriber" + "@" + "example.com",
		"first_name": "Jane",
	})
	if err != nil {
		return "", "", err
	}

	return domain.ID, contact.ID, nil
}
```

**How it works and pitfalls:**
- Typed structs (`Domain`, `Contact`, `Email`, `APIKey`, `Broadcast`, `Webhook`) also expose `Raw` for any extra API attributes returned by newer Resend API versions.
- For `APIKey` and `Webhook`, sensitive credentials (`token` and `signing_secret`) are redacted inside `Raw` and returned only through explicit `.Token()` and `.SigningSecret()` methods.

## 5. Test mail sending and signed webhooks offline

**Goal:** Exercise both outbound mail delivery and inbound signed webhooks in `go test` with zero live API calls.

**Setup:** Use `net/http/httptest` for the mock Resend API and `resend.NewWebhookVerifier` to sign test deliveries with a deterministic clock.

```go
func testMailAndWebhook(t *testing.T) {
	now := time.Unix(1750000000, 0)
	secret := "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"em_test_01"}`)
	}))
	defer api.Close()

	var delivered bool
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
				delivered = ev.Headers.SvixID == "msg_01"
				return nil
			}),
		},
	})

	if err := mail.Use("resend").Send(app.Context(), mail.Message{
		From:    mail.Addr("sender" + "@" + "example.com"),
		To:      []mail.Address{mail.Addr("recipient" + "@" + "example.com")},
		Subject: "Offline test",
		Text:    "Delivered to local mock server.",
	}); err != nil {
		t.Fatal(err)
	}

	verifier, err := resend.NewWebhookVerifier(secret, resend.WithWebhookClock(func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}
	body := `{"type":"email.delivered","data":{"email_id":"em_test_01"}}`
	sig, err := verifier.Sign("msg_01", now.Unix(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/resend/webhook", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Svix-Id", "msg_01")
	req.Header.Set("Svix-Timestamp", "1750000000")
	req.Header.Set("Svix-Signature", sig)
	app.Do(req).AssertStatus(http.StatusOK)

	if !delivered {
		t.Fatal("expected EmailDelivered listener to run")
	}
}
```
