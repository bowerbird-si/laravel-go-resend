package laravelresend

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/event"
	"go.laravel.com/web"
)

// WebhookHandler decodes a Resend webhook and dispatches a typed event.
// PHP equivalent: Resend\Laravel\Http\Controllers\WebhookController.
type WebhookHandler struct {
	// MaxBodyBytes caps a webhook payload. Zero permits only an empty body.
	// PHP equivalent: no body cap in WebhookController::handleWebhook.
	MaxBodyBytes int64
	// AllowUnverifiedWebhooks permits unsigned requests for local development and tests.
	// PHP equivalent: invoking WebhookController without its signature middleware.
	AllowUnverifiedWebhooks bool
}

// Handle dispatches known events and accepts unknown event types without dispatch.
// PHP equivalent: WebhookController::handleWebhook.
func (h WebhookHandler) Handle(r *web.Request) *web.Response {
	verified, ok := r.Context().Value(verifiedKey{}).(verifiedWebhook)
	if (!ok && !h.AllowUnverifiedWebhooks) || h.MaxBodyBytes < 0 {
		return web.Abort(http.StatusForbidden)
	}

	body, headers := verified.body, verified.headers
	if ok {
		if int64(len(body)) > h.MaxBodyBytes {
			return web.Abort(http.StatusRequestEntityTooLarge)
		}
	} else {
		var status int
		body, status = readWebhookBody(r.Request, h.MaxBodyBytes)
		if status != 0 {
			return web.Abort(status)
		}
		var err error
		headers, err = readWebhookHeaders(r.Header)
		if err != nil {
			return web.Abort(http.StatusForbidden)
		}
	}

	eventType, payload, err := parseWebhookPayload(body)
	if err != nil {
		return web.Text("Invalid payload").WithStatus(http.StatusBadRequest)
	}
	build, ok := webhookEvents[eventType]
	if !ok {
		return web.Text("")
	}
	if err := event.Dispatch(r, build(WebhookPayload{Payload: payload, RawPayload: body, Headers: headers})); err != nil {
		return web.Fail(err)
	}
	return web.Text("Webhook handled")
}

var errInvalidPayload = errors.New("invalid webhook payload")

func parseWebhookPayload(body []byte) (string, map[string]any, error) {
	if !utf8.Valid(body) {
		return "", nil, errInvalidPayload
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return "", nil, errInvalidPayload
	}
	payload := make(map[string]any)
	var hasType bool
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return "", nil, errInvalidPayload
		}
		key := token.(string) // An object key token is always a string.
		if strings.EqualFold(key, "type") {
			if hasType {
				return "", nil, errInvalidPayload
			}
			hasType = true
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			return "", nil, errInvalidPayload
		}
		payload[key] = value
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return "", nil, errInvalidPayload
	}
	eventType, ok := payload["type"].(string)
	if !ok || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return "", nil, errInvalidPayload
	}
	return eventType, payload, nil
}
