package resend

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// Errors returned by the client and verifier can be matched with errors.Is.
var (
	// ErrInvalidAPIKey indicates an empty key or one containing whitespace or controls.
	ErrInvalidAPIKey = errors.New("invalid Resend API key")
	// ErrInvalidBaseURL indicates an unsafe or malformed API URL (PHP equivalent: Resend\ValueObjects\Transporter\BaseUri).
	ErrInvalidBaseURL = errors.New("invalid Resend base URL")
	// ErrInvalidArgument indicates an invalid service argument (PHP equivalent: InvalidArgumentException).
	ErrInvalidArgument = errors.New("invalid Resend argument")
	// ErrHeaderInjection indicates unsafe characters in a header-bearing field.
	ErrHeaderInjection = errors.New("invalid characters in header field")
	// ErrInvalidAttachment indicates invalid attachment metadata or content.
	ErrInvalidAttachment = errors.New("invalid attachment")
	// ErrAttachmentTooLarge indicates that attachments exceed the configured budget.
	ErrAttachmentTooLarge = errors.New("attachments exceed size limit")
	// ErrRedirectNotAllowed indicates a refused HTTP redirect.
	ErrRedirectNotAllowed = errors.New("HTTP redirects are disabled for Resend")
	// ErrResponseTooLarge indicates that the API response exceeded the configured limit.
	ErrResponseTooLarge = errors.New("response exceeds Resend size limit")
	// ErrTransport identifies a failed exchange (PHP equivalent: Resend\Exceptions\TransporterException).
	ErrTransport = errors.New("transport error from Resend")
	// ErrUnserializableResponse identifies an unreadable API response (PHP equivalent: Resend\Exceptions\UnserializableResponse).
	ErrUnserializableResponse = errors.New("unserializable Resend response")
	// ErrAPI identifies a Resend API error (PHP equivalent: Resend\Exceptions\ErrorException).
	ErrAPI = errors.New("API error from Resend")
	// ErrWebhookVerification identifies a failed verification (PHP equivalent: Resend\Exceptions\WebhookSignatureVerificationException).
	ErrWebhookVerification = errors.New("webhook verification failed")
	// ErrMissingWebhookHeaders indicates a missing or empty Svix header.
	ErrMissingWebhookHeaders = errors.New("missing webhook headers")
	// ErrDuplicateWebhookHeaders indicates repeated Svix headers.
	ErrDuplicateWebhookHeaders = errors.New("duplicate webhook headers")
	// ErrInvalidWebhookSecret indicates invalid base64 signing key material.
	ErrInvalidWebhookSecret = errors.New("invalid webhook signing secret")
	// ErrInvalidWebhookTimestamp indicates a timestamp other than a nonnegative decimal integer.
	ErrInvalidWebhookTimestamp = errors.New("invalid webhook timestamp")
	// ErrWebhookTimestampTooOld indicates a timestamp earlier than the accepted window.
	ErrWebhookTimestampTooOld = errors.New("webhook timestamp too old")
	// ErrWebhookTimestampTooNew indicates a timestamp later than the accepted window.
	ErrWebhookTimestampTooNew = errors.New("webhook timestamp too new")
	// ErrWebhookSignatureMismatch indicates that no supported signature matched the payload.
	ErrWebhookSignatureMismatch = errors.New("webhook signature mismatch")
)

// APIError contains an error returned by the API. PHP equivalent: Resend\Exceptions\ErrorException.
type APIError struct {
	// StatusCode is the API error code, or the HTTP status when the body omits it. PHP equivalent: ErrorException::getErrorCode.
	StatusCode int
	// HTTPStatus is the actual HTTP response status code.
	HTTPStatus int
	// Name is the API error type. PHP equivalent: ErrorException::getErrorType.
	Name string
	// Message is the redacted API error message. PHP equivalent: ErrorException::getErrorMessage.
	Message string
}

// Error returns the API error message. PHP equivalent: ErrorException::getMessage.
func (e *APIError) Error() string {
	return fmt.Sprintf("%s (HTTP %d, %s): %s", ErrAPI, e.HTTPStatus, e.Name, e.Message)
}

// Unwrap allows errors.Is to match ErrAPI.
func (e *APIError) Unwrap() error { return ErrAPI }

// TransportError contains a sanitized failure from the HTTP client. PHP equivalent: Resend\Exceptions\TransporterException.
type TransportError struct {
	// Cause describes the transport failure with credentials removed.
	Cause error
}

// Error formats the sanitized transport failure. PHP equivalent: TransporterException::getMessage.
func (e *TransportError) Error() string { return fmt.Sprintf("%s: %v", ErrTransport, e.Cause) }

// Unwrap exposes ErrTransport and the sanitized cause.
func (e *TransportError) Unwrap() []error { return []error{ErrTransport, e.Cause} }

// UnserializableResponseError describes a response that could not be decoded. PHP equivalent: Resend\Exceptions\UnserializableResponse.
type UnserializableResponseError struct {
	// StatusCode is the HTTP response status code.
	StatusCode int
	// ContentType is the sanitized HTTP Content-Type.
	ContentType string
	// BodySnippet is a sanitized prefix of the body, capped at 200 bytes.
	// Credential-bearing endpoints omit this field.
	BodySnippet string

	reason string
}

// Error formats the response failure. PHP equivalent: UnserializableResponse::getMessage.
func (e *UnserializableResponseError) Error() string {
	message := fmt.Sprintf("%s (HTTP %d, content type %q): %s", ErrUnserializableResponse, e.StatusCode, e.ContentType, e.reason)
	if e.BodySnippet != "" {
		message += fmt.Sprintf(": %q", e.BodySnippet)
	}
	return message
}

// Unwrap allows errors.Is to match ErrUnserializableResponse.
func (e *UnserializableResponseError) Unwrap() error { return ErrUnserializableResponse }

// WebhookVerificationError describes a failed signature check. PHP equivalent: Resend\Exceptions\WebhookSignatureVerificationException.
type WebhookVerificationError struct {
	// Reason is the specific validation sentinel.
	Reason error
}

// Error formats the signature check failure. PHP equivalent: WebhookSignatureVerificationException::getMessage.
func (e *WebhookVerificationError) Error() string {
	return fmt.Sprintf("%s: %v", ErrWebhookVerification, e.Reason)
}

// Unwrap exposes ErrWebhookVerification and the specific reason.
func (e *WebhookVerificationError) Unwrap() []error {
	return []error{ErrWebhookVerification, e.Reason}
}

func responseError(status int, contentType string, body []byte, reason, key string, omitBody bool) error {
	if omitBody {
		// Header values and decoder errors can also contain response credentials.
		return &UnserializableResponseError{StatusCode: status, reason: "response body omitted for credential-bearing endpoint"}
	}
	snippet := scrub(string(body), key)
	return &UnserializableResponseError{
		StatusCode: status, ContentType: scrub(contentType, key),
		BodySnippet: snippet[:min(len(snippet), 200)], reason: scrub(reason, key),
	}
}

func parseResponse(status int, contentType string, body []byte, key string, omitBody bool) error {
	unreadable := func(reason string) error {
		return responseError(status, contentType, body, reason, key, omitBody)
	}
	mediaType, _, _ := mime.ParseMediaType(contentType)
	switch {
	case mediaType != "application/json" && !(strings.HasPrefix(mediaType, "application/") && strings.HasSuffix(mediaType, "+json")):
		return unreadable("unexpected content type")
	case len(bytes.TrimSpace(body)) == 0:
		return unreadable("empty body")
	case !json.Valid(body):
		return unreadable("invalid JSON")
	case status < 200 || (status >= 300 && status < 400):
		return unreadable("unexpected HTTP status")
	case status < 300:
		return nil
	}

	if omitBody {
		// Structured API errors on credential-bearing endpoints omit provider
		// diagnostics so echoed tokens or signing secrets cannot leak.
		return &APIError{
			StatusCode: status,
			HTTPStatus: status,
			Name:       http.StatusText(status),
			Message:    "API error details omitted for credential-bearing endpoint",
		}
	}

	var top Resource
	_ = decodeJSON(body, &top) // Non-object JSON has no structured error details.
	details := top
	if value := top["error"]; value != nil {
		switch value := value.(type) {
		case map[string]any:
			details = Resource(value)
		case string:
			details = Resource{"message": value}
		}
	}

	name := details.String("type")
	if name == "" {
		name = details.String("name")
	}
	if name == "" {
		name = top.String("name")
	}
	if name == "" {
		name = http.StatusText(status)
	}
	message := details.String("message")
	if message == "" {
		message = top.String("message")
	}
	code := providerStatusCode(details, providerStatusCode(top, status))
	return &APIError{StatusCode: code, HTTPStatus: status, Name: scrub(name, key), Message: scrub(message, key)}
}

func providerStatusCode(details Resource, fallback int) int {
	for _, field := range []string{"code", "statusCode"} {
		if code, err := strconv.Atoi(fmt.Sprint(details[field])); err == nil && code > 0 {
			return code
		}
	}
	return fallback
}

func scrub(message, key string) string {
	if key == "" {
		return message
	}
	encoded, _ := json.Marshal(key)
	escaped := string(encoded[1 : len(encoded)-1])
	if escaped != key {
		message = strings.ReplaceAll(message, escaped, redacted)
	}
	goEscaped := strconv.Quote(key)
	goEscaped = goEscaped[1 : len(goEscaped)-1]
	if goEscaped != key {
		message = strings.ReplaceAll(message, goEscaped, redacted)
	}
	return strings.ReplaceAll(message, key, redacted)
}
