// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// SegmentsService manages segments. Use the service on Client.
// PHP equivalent: Resend\Service\Segment.
type SegmentsService struct {
	t *transport
}

// Get retrieves segments.
// PHP equivalent: Resend\Service\Segment::get.
func (s SegmentsService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("segments/%s", id), nil, nil, RequestOptions{})
}

// Create creates segments.
// PHP equivalent: Resend\Service\Segment::create.
func (s SegmentsService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("segments"), nil, parameters, RequestOptions{})
}

// List lists segments.
// PHP equivalent: Resend\Service\Segment::list.
func (s SegmentsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("segments"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates segments.
// PHP equivalent: Resend\Service\Segment::update.
func (s SegmentsService) Update(ctx context.Context, id string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("segments/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes segments.
// PHP equivalent: Resend\Service\Segment::remove.
func (s SegmentsService) Remove(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("segments/%s", id), nil, nil, RequestOptions{})
}
