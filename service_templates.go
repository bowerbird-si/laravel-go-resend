// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// TemplatesService manages templates. Use the service on Client.
// PHP equivalent: Resend\Service\Template.
type TemplatesService struct {
	t *transport
}

// Get retrieves templates.
// PHP equivalent: Resend\Service\Template::get.
func (s TemplatesService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("templates/%s", id), nil, nil, RequestOptions{})
}

// Create creates templates.
// PHP equivalent: Resend\Service\Template::create.
func (s TemplatesService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return emailFieldsRequest[Resource](ctx, s.t, http.MethodPost, route("templates"), parameters, RequestOptions{})
}

// List lists templates.
// PHP equivalent: Resend\Service\Template::list.
func (s TemplatesService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("templates"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates templates.
// PHP equivalent: Resend\Service\Template::update.
func (s TemplatesService) Update(ctx context.Context, id string, parameters Resource) (Resource, error) {
	return emailFieldsRequest[Resource](ctx, s.t, http.MethodPatch, route("templates/%s", id), parameters, RequestOptions{})
}

// Remove removes templates.
// PHP equivalent: Resend\Service\Template::remove.
func (s TemplatesService) Remove(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("templates/%s", id), nil, nil, RequestOptions{})
}

// Publish publishes templates.
// PHP equivalent: Resend\Service\Template::publish.
func (s TemplatesService) Publish(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("templates/%s/publish", id), nil, nil, RequestOptions{})
}

// Duplicate duplicates templates.
// PHP equivalent: Resend\Service\Template::duplicate.
func (s TemplatesService) Duplicate(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("templates/%s/duplicate", id), nil, nil, RequestOptions{})
}
