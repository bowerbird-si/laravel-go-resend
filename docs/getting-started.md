# Getting started

Install `laravel-go-resend`, send an email with the stdlib-only core client, and wire the mail transport and webhook endpoint into a Laravel for Go application.

## Prerequisites

- Go 1.27 or newer
- A Resend API key (`RESEND_API_KEY`) for live delivery, or a local `httptest.Server` for offline tests
- For the Laravel adapter: `go.laravel.com` v0.4.0

## Install

```sh
go get github.com/bowerbird-si/laravel-go-resend
```

The root package `github.com/bowerbird-si/laravel-go-resend` imports only the Go standard library. Import `github.com/bowerbird-si/laravel-go-resend/laravelresend` when integrating with Laravel for Go.

## Send an email with the core client

Construct a `*resend.Client` with `resend.New` (or `resend.NewFromEnv`) and call `client.Emails.Send`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	resend "github.com/bowerbird-si/laravel-go-resend"
)

func main() {
	client, err := resend.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	sent, err := client.Emails.Send(context.Background(), resend.SendEmailRequest{
		From:    "Sender <sender" + "@" + "example.com>",
		To:      []string{"recipient" + "@" + "example.com"},
		Subject: "Welcome",
		HTML:    "<p>Hello from Go.</p>",
		Text:    "Hello from Go.",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent.ID)
}
```

## Register the Laravel for Go package

Add `laravelresend.New()` to `laravel.Options.Packages`. It registers the Resend client service, binds the `resend` mail transport, and mounts `POST /resend/webhook` on the bare router.

```go
appOptions := laravel.Options{
	Packages: []laravel.Package{
		laravelresend.New(),
	},
	Listeners: []laravel.Listener{
		laravel.Listen(func(ctx context.Context, ev laravelresend.EmailDelivered) error {
			// Deduplicate deliveries with ev.Headers.SvixID.
			return nil
		}),
	},
}
```

Set `RESEND_API_KEY` and `RESEND_WEBHOOK_SECRET` in `.env`, then send mail through `mail.Use("resend")` or resolve the full API client with `laravelresend.Client(ctx)`:

```go
err := mail.Use("resend").Send(ctx, mail.Message{
	From:    mail.Addr("sender" + "@" + "example.com"),
	To:      []mail.Address{mail.Addr("recipient" + "@" + "example.com")},
	Subject: "Welcome",
	Text:    "Hello from Laravel for Go.",
})
```

## Next

- [Configuration](configuration.md) for environment variables, defaults, and client options.
- [Webhooks](webhooks.md) for Svix signature verification and all 37 event types.
- [Cookbook](cookbook.md) for complete recipes including attachments, batch sends, and offline tests.
