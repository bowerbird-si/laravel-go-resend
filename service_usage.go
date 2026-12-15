// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// UsageService manages account usage. Use the service on Client.
// PHP equivalent: Resend\Service\Usage.
type UsageService struct {
	t *transport
}

// Get retrieves account usage.
// PHP equivalent: Resend\Service\Usage::get.
func (s UsageService) Get(ctx context.Context) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("usage"), nil, nil, RequestOptions{})
}
