// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// ContactPropertiesService manages contactProperties. Use the service on Client.
// PHP equivalent: Resend\Service\ContactProperty.
type ContactPropertiesService struct {
	t *transport
}

// Get retrieves contactProperties.
// PHP equivalent: Resend\Service\ContactProperty::get.
func (s ContactPropertiesService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("contact-properties/%s", id), nil, nil, RequestOptions{})
}

// Create creates contactProperties.
// PHP equivalent: Resend\Service\ContactProperty::create.
func (s ContactPropertiesService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("contact-properties"), nil, parameters, RequestOptions{})
}

// List lists contactProperties.
// PHP equivalent: Resend\Service\ContactProperty::list.
func (s ContactPropertiesService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("contact-properties"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates contactProperties.
// PHP equivalent: Resend\Service\ContactProperty::update.
func (s ContactPropertiesService) Update(ctx context.Context, id string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("contact-properties/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes contactProperties.
// PHP equivalent: Resend\Service\ContactProperty::remove.
func (s ContactPropertiesService) Remove(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("contact-properties/%s", id), nil, nil, RequestOptions{})
}
