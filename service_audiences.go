// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// AudiencesService manages audiences. Use the service on Client.
// PHP equivalent: Resend\Service\Audience.
type AudiencesService struct {
	t *transport
}

// Get retrieves audiences.
// PHP equivalent: Resend\Service\Audience::get.
func (s AudiencesService) Get(ctx context.Context, id string) (Audience, error) {
	return request[Audience](ctx, s.t, http.MethodGet, route("audiences/%s", id), nil, nil, RequestOptions{})
}

// Create creates audiences.
// PHP equivalent: Resend\Service\Audience::create.
func (s AudiencesService) Create(ctx context.Context, parameters Resource) (Audience, error) {
	return request[Audience](ctx, s.t, http.MethodPost, route("audiences"), nil, parameters, RequestOptions{})
}

// List lists audiences.
// PHP equivalent: Resend\Service\Audience::list.
func (s AudiencesService) List(ctx context.Context, options ...ListOptions) (Collection[Audience], error) {
	return request[Collection[Audience]](ctx, s.t, http.MethodGet, route("audiences"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Remove removes audiences.
// PHP equivalent: Resend\Service\Audience::remove.
func (s AudiencesService) Remove(ctx context.Context, id string) (Audience, error) {
	return request[Audience](ctx, s.t, http.MethodDelete, route("audiences/%s", id), nil, nil, RequestOptions{})
}
