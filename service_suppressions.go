// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// SuppressionsService manages suppressions. Use the service on Client.
// PHP equivalent: Resend\Service\Suppression.
type SuppressionsService struct {
	t *transport

	// Batch provides the batch endpoints. PHP equivalent: Resend\Service\Suppression::$batch.
	Batch SuppressionsBatchService
}

// Get retrieves suppressions.
// PHP equivalent: Resend\Service\Suppression::get.
func (s SuppressionsService) Get(ctx context.Context, idOrEmail string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("suppressions/%s", idOrEmail), nil, nil, RequestOptions{})
}

// List lists suppressions.
// PHP equivalent: Resend\Service\Suppression::list.
func (s SuppressionsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("suppressions"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Remove removes suppressions.
// PHP equivalent: Resend\Service\Suppression::remove.
func (s SuppressionsService) Remove(ctx context.Context, idOrEmail string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("suppressions/%s", idOrEmail), nil, nil, RequestOptions{})
}

// Add adds suppressions.
// PHP equivalent: Resend\Service\Suppression::add.
func (s SuppressionsService) Add(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("suppressions"), nil, parameters, RequestOptions{})
}

// SuppressionsBatchService manages a batch of suppressions. Use the service on Client.
// PHP equivalent: Resend\Service\Suppressions\Batch.
type SuppressionsBatchService struct {
	t *transport
}

// Add adds a batch of suppressions.
// PHP equivalent: Resend\Service\Suppressions\Batch::add.
func (s SuppressionsBatchService) Add(ctx context.Context, parameters Resource) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodPost, route("suppressions/batch/add"), nil, parameters, RequestOptions{})
}

// Remove removes a batch of suppressions.
// PHP equivalent: Resend\Service\Suppressions\Batch::remove.
func (s SuppressionsBatchService) Remove(ctx context.Context, parameters Resource) (Collection[Resource], error) {
	return removeSuppressions(ctx, s.t, parameters)
}
