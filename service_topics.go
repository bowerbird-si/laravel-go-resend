// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// TopicsService manages topics. Use the service on Client.
// PHP equivalent: Resend\Service\Topic.
type TopicsService struct {
	t *transport
}

// Get retrieves topics.
// PHP equivalent: Resend\Service\Topic::get.
func (s TopicsService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("topics/%s", id), nil, nil, RequestOptions{})
}

// List lists topics.
// PHP equivalent: Resend\Service\Topic::list.
func (s TopicsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("topics"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates topics.
// PHP equivalent: Resend\Service\Topic::update.
func (s TopicsService) Update(ctx context.Context, id string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("topics/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes topics.
// PHP equivalent: Resend\Service\Topic::remove.
func (s TopicsService) Remove(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("topics/%s", id), nil, nil, RequestOptions{})
}

// Create creates topics.
// PHP equivalent: Resend\Service\Topic::create.
func (s TopicsService) Create(ctx context.Context, parameters Resource, options ...RequestOptions) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("topics"), nil, parameters, first(options))
}
