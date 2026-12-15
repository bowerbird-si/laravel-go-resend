package laravelresend_test

import (
	"context"

	resend "github.com/bowerbird-si/laravel-go-resend"
	"github.com/bowerbird-si/laravel-go-resend/laravelresend"
	laravel "go.laravel.com"
	"go.laravel.com/mail"
)

func ExampleNew() {
	options := laravel.Options{
		Packages: []laravel.Package{laravelresend.New(func(cfg *laravelresend.Config) {
			cfg.Path = "mail-events"
		})},
		Listeners: []laravel.Listener{laravel.Listen(func(ctx context.Context, sent laravelresend.EmailSent) error {
			// Use sent.Headers.SvixID as the delivery's deduplication key.
			return nil
		})},
	}
	_ = options
}

func ExampleClient() {
	send := func(ctx context.Context) error {
		client, err := laravelresend.Client(ctx)
		if err != nil {
			return err
		}
		_, err = client.Emails.Send(ctx, resend.SendEmailRequest{
			From: "sender@example.com",
			To:   []string{"recipient@example.com"},
			Text: "Hello from Resend.",
		})
		return err
	}
	_ = send
}

func ExampleTransport() {
	send := func(ctx context.Context) error {
		return mail.Use("resend").Send(ctx, mail.Message{
			From:    mail.Addr("sender@example.com"),
			To:      []mail.Address{mail.Addr("recipient@example.com")},
			Subject: "Example message",
			Text:    "Hello from Resend.",
		})
	}
	_ = send
}
