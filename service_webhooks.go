// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// WebhooksService manages webhooks. Use the service on Client.
// PHP equivalent: Resend\Service\Webhook.
type WebhooksService struct {
	t *transport

	// Events provides the event endpoints. PHP equivalent: Resend\Service\Webhook::$events.
	Events WebhooksEventsService
}

// Get retrieves webhooks.
// PHP equivalent: Resend\Service\Webhook::get.
func (s WebhooksService) Get(ctx context.Context, id string) (Webhook, error) {
	return request[Webhook](ctx, s.t, http.MethodGet, route("webhooks/%s", id), nil, nil, RequestOptions{})
}

// Create creates webhooks.
// PHP equivalent: Resend\Service\Webhook::create.
func (s WebhooksService) Create(ctx context.Context, parameters Resource) (Webhook, error) {
	return request[Webhook](ctx, s.t, http.MethodPost, route("webhooks"), nil, parameters, RequestOptions{})
}

// List lists webhooks.
// PHP equivalent: Resend\Service\Webhook::list.
func (s WebhooksService) List(ctx context.Context, options ...ListOptions) (Collection[Webhook], error) {
	return request[Collection[Webhook]](ctx, s.t, http.MethodGet, route("webhooks"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates webhooks.
// PHP equivalent: Resend\Service\Webhook::update.
func (s WebhooksService) Update(ctx context.Context, id string, parameters Resource) (Webhook, error) {
	return request[Webhook](ctx, s.t, http.MethodPatch, route("webhooks/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes webhooks.
// PHP equivalent: Resend\Service\Webhook::remove.
func (s WebhooksService) Remove(ctx context.Context, id string) (Webhook, error) {
	return request[Webhook](ctx, s.t, http.MethodDelete, route("webhooks/%s", id), nil, nil, RequestOptions{})
}

// RotateSigningSecret rotates the signing secret for a webhook.
// PHP equivalent: Resend\Service\Webhook::rotateSigningSecret.
func (s WebhooksService) RotateSigningSecret(ctx context.Context, id string) (Webhook, error) {
	return request[Webhook](ctx, s.t, http.MethodPost, route("webhooks/%s/signing-secret/rotate", id), nil, nil, RequestOptions{})
}

// Verify checks a webhook payload with the supplied signing secret.
// PHP equivalent: Resend\Service\Webhook::verify.
func (s WebhooksService) Verify(payload []byte, headers http.Header, secret string, options ...WebhookOption) error {
	return VerifyWebhookSignature(payload, headers, secret, options...)
}

// WebhooksEventsService manages events for a webhook. Use the service on Client.
// PHP equivalent: Resend\Service\Webhooks\Event.
type WebhooksEventsService struct {
	t *transport

	// Attempts provides the eventattempt endpoints. PHP equivalent: Resend\Service\Webhooks\Event::$attempts.
	Attempts WebhooksEventsAttemptsService
}

// Get retrieves events for a webhook.
// PHP equivalent: Resend\Service\Webhooks\Event::get.
func (s WebhooksEventsService) Get(ctx context.Context, webhookID, eventID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("webhooks/%s/events/%s", webhookID, eventID), nil, nil, RequestOptions{})
}

// List lists events for a webhook.
// PHP equivalent: Resend\Service\Webhooks\Event::list.
func (s WebhooksEventsService) List(ctx context.Context, webhookID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("webhooks/%s/events", webhookID), listQuery(first(options), queryWebhookEvents), nil, RequestOptions{})
}

// Replay replays events for a webhook.
// PHP equivalent: Resend\Service\Webhooks\Event::replay.
func (s WebhooksEventsService) Replay(ctx context.Context, webhookID, eventID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("webhooks/%s/events/%s/replay", webhookID, eventID), nil, nil, RequestOptions{})
}

// WebhooksEventsAttemptsService manages attempts to deliver a webhook event. Use the service on Client.
// PHP equivalent: Resend\Service\Webhooks\EventAttempt.
type WebhooksEventsAttemptsService struct {
	t *transport
}

// List lists attempts to deliver a webhook event.
// PHP equivalent: Resend\Service\Webhooks\EventAttempt::list.
func (s WebhooksEventsAttemptsService) List(ctx context.Context, webhookID, eventID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("webhooks/%s/events/%s/attempts", webhookID, eventID), listQuery(first(options), queryWebhookEvents), nil, RequestOptions{})
}
