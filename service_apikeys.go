// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// APIKeysService manages API keys. Use the service on Client.
// PHP equivalent: Resend\Service\ApiKey.
type APIKeysService struct {
	t *transport
}

// Create creates API keys.
// PHP equivalent: Resend\Service\ApiKey::create.
func (s APIKeysService) Create(ctx context.Context, parameters Resource) (APIKey, error) {
	return request[APIKey](ctx, s.t, http.MethodPost, route("api-keys"), nil, parameters, RequestOptions{})
}

// List lists API keys.
// PHP equivalent: Resend\Service\ApiKey::list.
func (s APIKeysService) List(ctx context.Context, options ...ListOptions) (Collection[APIKey], error) {
	return request[Collection[APIKey]](ctx, s.t, http.MethodGet, route("api-keys"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates API keys.
// PHP equivalent: Resend\Service\ApiKey::update.
func (s APIKeysService) Update(ctx context.Context, id string, parameters Resource) (APIKey, error) {
	return request[APIKey](ctx, s.t, http.MethodPatch, route("api-keys/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes API keys.
// PHP equivalent: Resend\Service\ApiKey::remove.
func (s APIKeysService) Remove(ctx context.Context, id string) (APIKey, error) {
	return request[APIKey](ctx, s.t, http.MethodDelete, route("api-keys/%s", id), nil, nil, RequestOptions{})
}
