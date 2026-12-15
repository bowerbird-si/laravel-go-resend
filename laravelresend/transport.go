package laravelresend

import (
	"context"
	"errors"
	"maps"
	"math"
	"mime"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	resend "github.com/bowerbird-si/laravel-go-resend"
	"go.laravel.com/mail"
)

const emailIDHeader = "X-Resend-Email-ID"

// Transport sends Laravel mail through Resend.
// PHP equivalent: Resend\Laravel\Transport\ResendTransportFactory.
type Transport struct {
	client func() (*resend.Client, error)
}

var _ mail.Transport = (*Transport)(nil)

// NewTransport creates a transport that uses client for each message.
// PHP equivalent: ResendTransportFactory::__construct.
func NewTransport(client *resend.Client) *Transport {
	return &Transport{client: func() (*resend.Client, error) {
		if client == nil {
			return nil, ErrAPIKeyMissing
		}
		return client, nil
	}}
}

// String returns the Laravel mailer name. PHP equivalent: ResendTransportFactory::__toString.
func (*Transport) String() string { return mailerName }

// Send delivers email and stores its Resend ID in X-Resend-Email-ID.
// PHP equivalent: ResendTransportFactory::doSend.
func (t *Transport) Send(ctx context.Context, email *mail.Email) error {
	if t == nil || t.client == nil {
		return ErrAPIKeyMissing
	}
	client, err := t.client()
	if err != nil {
		return err
	}
	request, options, err := emailRequest(ctx, email)
	if err != nil {
		return rejectEmail(err)
	}
	sent, err := client.Emails.Send(ctx, request, options)
	if err != nil {
		return rejectEmail(err)
	}
	statusCode := sent.Raw.String("statusCode")
	if number, ok := sent.Raw.Number("statusCode"); ok {
		statusCode = number.String()
	}
	status, rejectedByCode := parseProviderStatusCode(statusCode)
	if responseError := sent.Raw["error"]; rejectedByCode || strings.TrimSpace(sent.ID) == "" ||
		strings.ContainsFunc(sent.ID, unicode.IsControl) || (responseError != nil && responseError != "") {
		reason := sent.Raw.String("message")
		if reason == "" {
			reason = "Unknown error"
		}
		return &mail.RejectedError{
			Provider: "Resend", Status: status,
			Err: reasonWithCause{reason: reason, cause: resend.ErrAPI},
		}
	}
	headers := make(map[string]string, len(email.Headers)+1)
	for name, value := range email.Headers {
		if !strings.EqualFold(name, emailIDHeader) {
			headers[name] = value
		}
	}
	headers[emailIDHeader] = sent.ID
	email.Headers = headers
	return nil
}

func parseProviderStatusCode(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 400 {
		return 0, false
	}
	if value <= 599 {
		return int(value), true
	}
	return 0, true
}

func rejectEmail(err error) *mail.RejectedError {
	reason := err.Error()
	var status int
	var api *resend.APIError
	var unreadable *resend.UnserializableResponseError
	switch {
	case errors.As(err, &api):
		status = api.HTTPStatus
		if api.Message != "" {
			reason = api.Message
		}
	case errors.As(err, &unreadable):
		status = unreadable.StatusCode
	}
	return &mail.RejectedError{
		Provider: "Resend", Status: status,
		Err: reasonWithCause{reason, err},
	}
}

// reasonWithCause retains the provider error while presenting PHP's message.
type reasonWithCause struct {
	reason string
	cause  error
}

func (e reasonWithCause) Error() string {
	return "Request to the Resend API failed. Reason: " + e.reason
}
func (e reasonWithCause) Unwrap() error { return e.cause }

func emailRequest(ctx context.Context, email *mail.Email) (resend.SendEmailRequest, resend.RequestOptions, error) {
	var request resend.SendEmailRequest
	var options resend.RequestOptions
	if email == nil {
		return request, options, resend.ErrInvalidArgument
	}
	for _, addresses := range [][]mail.Address{{email.From}, email.To, email.CC, email.BCC, email.ReplyTo} {
		for _, address := range addresses {
			if strings.ContainsAny(address.Email+address.Name, "\r\n\x00") {
				return request, options, resend.ErrHeaderInjection
			}
		}
	}
	request = resend.SendEmailRequest{
		From: email.From.String(), To: primaryRecipients(email),
		CC: formatAddresses(email.CC), BCC: formatAddresses(email.BCC),
		ReplyTo: formatAddresses(email.ReplyTo), Subject: email.Subject,
		HTML: email.HTML, Text: email.Text,
	}
	seen := make(map[string]bool, len(email.Headers))
	for name, value := range email.Headers {
		folded := strings.ToLower(name)
		switch folded {
		case "from", "to", "cc", "bcc", "subject", "content-type", "sender", "reply-to", "x-resend-email-id":
			continue
		}
		if seen[folded] {
			return request, options, resend.ErrHeaderInjection
		}
		seen[folded] = true
		if folded == "resend-idempotency-key" {
			options.IdempotencyKey = value
			continue
		}
		if request.Headers == nil {
			request.Headers = make(map[string]string)
		}
		request.Headers[name] = value
	}
	for _, name := range slices.Sorted(maps.Keys(email.Tags)) {
		request.Tags = append(request.Tags, resend.Tag{Name: name, Value: email.Tags[name]})
	}
	var err error
	request.Attachments, err = emailAttachments(ctx, email.Attachments)
	return request, options, err
}

func primaryRecipients(email *mail.Email) []string {
	var recipients []string
	for _, address := range email.To {
		if !email.HasCC(address.Email) && !email.HasBCC(address.Email) {
			recipients = append(recipients, address.String())
		}
	}
	return recipients
}

func formatAddresses(addresses []mail.Address) []string {
	var formatted []string
	for _, address := range addresses {
		formatted = append(formatted, address.String())
	}
	return formatted
}

func emailAttachments(ctx context.Context, attachments []mail.Attachment) ([]resend.Attachment, error) {
	var result []resend.Attachment
	remaining := int64(mail.AttachmentLimit)
	for _, attachment := range attachments {
		item := resend.Attachment{
			Filename: attachment.Name(), ContentType: attachment.ContentType(),
			ContentID: attachment.ContentID(), Path: attachment.URL(),
		}
		if item.Path == "" {
			// Laravel caps Read per attachment. Its remaining-budget reader is
			// private, so enforce the cumulative cap before encoding the bytes.
			data, err := attachment.Read(ctx)
			if err != nil {
				return nil, err
			}
			size := int64(len(data))
			if size > remaining {
				return nil, resend.ErrAttachmentTooLarge
			}
			remaining -= size
			mediaType, _, _ := mime.ParseMediaType(item.ContentType)
			if mediaType == "text/calendar" {
				if !utf8.Valid(data) {
					return nil, resend.ErrInvalidAttachment
				}
				item.Content = string(data)
			} else {
				item.ContentBytes = data
			}
		}
		result = append(result, item)
	}
	return result, nil
}
