// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// EventsService manages an automation event. Use the service on Client.
// PHP equivalent: Resend\Service\Event.
type EventsService struct {
	t *transport
}

// Get retrieves an automation event.
// PHP equivalent: Resend\Service\Event::get.
func (s EventsService) Get(ctx context.Context, identifier string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("events/%s", identifier), nil, nil, RequestOptions{})
}

// Create creates an automation event.
// PHP equivalent: Resend\Service\Event::create.
func (s EventsService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("events"), nil, parameters, RequestOptions{})
}

// List lists an automation event.
// PHP equivalent: Resend\Service\Event::list.
func (s EventsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("events"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates an automation event.
// PHP equivalent: Resend\Service\Event::update.
func (s EventsService) Update(ctx context.Context, identifier string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("events/%s", identifier), nil, parameters, RequestOptions{})
}

// Remove removes an automation event.
// PHP equivalent: Resend\Service\Event::remove.
func (s EventsService) Remove(ctx context.Context, identifier string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("events/%s", identifier), nil, nil, RequestOptions{})
}

// Send sends an automation event.
// PHP equivalent: Resend\Service\Event::send.
func (s EventsService) Send(ctx context.Context, parameters Resource, options ...RequestOptions) (Resource, error) {
	return sendEvent(ctx, s.t, parameters, first(options))
}
