// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// BroadcastsService manages broadcasts. Use the service on Client.
// PHP equivalent: Resend\Service\Broadcast.
type BroadcastsService struct {
	t *transport

	// ClickedLinks provides the clickedlink endpoints. PHP equivalent: Resend\Service\Broadcast::$clickedLinks.
	ClickedLinks BroadcastsClickedLinksService
}

// Get retrieves broadcasts.
// PHP equivalent: Resend\Service\Broadcast::get.
func (s BroadcastsService) Get(ctx context.Context, id string) (Broadcast, error) {
	return request[Broadcast](ctx, s.t, http.MethodGet, route("broadcasts/%s", id), nil, nil, RequestOptions{})
}

// Create creates broadcasts.
// PHP equivalent: Resend\Service\Broadcast::create.
func (s BroadcastsService) Create(ctx context.Context, parameters Resource) (Broadcast, error) {
	return emailFieldsRequest[Broadcast](ctx, s.t, http.MethodPost, route("broadcasts"), parameters, RequestOptions{})
}

// List lists broadcasts.
// PHP equivalent: Resend\Service\Broadcast::list.
func (s BroadcastsService) List(ctx context.Context, options ...ListOptions) (Collection[Broadcast], error) {
	return request[Collection[Broadcast]](ctx, s.t, http.MethodGet, route("broadcasts"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates broadcasts.
// PHP equivalent: Resend\Service\Broadcast::update.
func (s BroadcastsService) Update(ctx context.Context, id string, parameters Resource) (Broadcast, error) {
	return emailFieldsRequest[Broadcast](ctx, s.t, http.MethodPatch, route("broadcasts/%s", id), parameters, RequestOptions{})
}

// Cancel cancels broadcasts.
// PHP equivalent: Resend\Service\Broadcast::cancel.
func (s BroadcastsService) Cancel(ctx context.Context, id string) (Broadcast, error) {
	return request[Broadcast](ctx, s.t, http.MethodPost, route("broadcasts/%s/cancel", id), nil, nil, RequestOptions{})
}

// Duplicate duplicates broadcasts.
// PHP equivalent: Resend\Service\Broadcast::duplicate.
func (s BroadcastsService) Duplicate(ctx context.Context, id string) (Broadcast, error) {
	return request[Broadcast](ctx, s.t, http.MethodPost, route("broadcasts/%s/duplicate", id), nil, nil, RequestOptions{})
}

// Remove removes broadcasts.
// PHP equivalent: Resend\Service\Broadcast::remove.
func (s BroadcastsService) Remove(ctx context.Context, id string) (Broadcast, error) {
	return request[Broadcast](ctx, s.t, http.MethodDelete, route("broadcasts/%s", id), nil, nil, RequestOptions{})
}

// Recipients lists the recipients of a broadcast.
// PHP equivalent: Resend\Service\Broadcast::recipients.
func (s BroadcastsService) Recipients(ctx context.Context, id string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("broadcasts/%s/recipients", id), listQuery(first(options), queryNormal, "type", "email", "bounce_type"), nil, RequestOptions{})
}

// Send sends a broadcast.
// PHP equivalent: Resend\Service\Broadcast::send.
func (s BroadcastsService) Send(ctx context.Context, id string, parameters Resource) (Broadcast, error) {
	return emailFieldsRequest[Broadcast](ctx, s.t, http.MethodPost, route("broadcasts/%s/send", id), parameters, RequestOptions{})
}

// BroadcastsClickedLinksService manages clicked links for a broadcast. Use the service on Client.
// PHP equivalent: Resend\Service\Broadcasts\ClickedLink.
type BroadcastsClickedLinksService struct {
	t *transport
}

// List lists clicked links for a broadcast.
// PHP equivalent: Resend\Service\Broadcasts\ClickedLink::list.
func (s BroadcastsClickedLinksService) List(ctx context.Context, broadcastID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("broadcasts/%s/clicked-links", broadcastID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}
