package resend_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/bowerbird-si/laravel-go-resend"
)

func Example() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"example-email"}`)
	}))
	defer server.Close()

	client, err := resend.New("example-key", resend.WithBaseURL(server.URL))
	if err != nil {
		fmt.Println(err)
		return
	}
	email, err := client.Emails.Send(context.Background(), resend.SendEmailRequest{
		From: "sender@example.com",
		To:   []string{"recipient@example.test"},
		Text: "Hello from Resend.",
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(email.ID)
	// Output: example-email
}
