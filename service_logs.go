// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// LogsService manages logs. Use the service on Client.
// PHP equivalent: Resend\Service\Log.
type LogsService struct {
	t *transport
}

// Get retrieves logs.
// PHP equivalent: Resend\Service\Log::get.
func (s LogsService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("logs/%s", id), nil, nil, RequestOptions{})
}

// List lists logs.
// PHP equivalent: Resend\Service\Log::list.
func (s LogsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("logs"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}
