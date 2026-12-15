// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// DomainsService manages domains. Use the service on Client.
// PHP equivalent: Resend\Service\Domain.
type DomainsService struct {
	t *transport

	// Claims provides the claim endpoints. PHP equivalent: Resend\Service\Domain::$claims.
	Claims DomainsClaimsService

	// Forge provides the forge endpoints. PHP equivalent: Resend\Service\Domain::$forge.
	Forge DomainsForgeService
}

// Get retrieves domains.
// PHP equivalent: Resend\Service\Domain::get.
func (s DomainsService) Get(ctx context.Context, id string) (Domain, error) {
	return request[Domain](ctx, s.t, http.MethodGet, route("domains/%s", id), nil, nil, RequestOptions{})
}

// Create creates domains.
// PHP equivalent: Resend\Service\Domain::create.
func (s DomainsService) Create(ctx context.Context, parameters Resource) (Domain, error) {
	return request[Domain](ctx, s.t, http.MethodPost, route("domains"), nil, parameters, RequestOptions{})
}

// List lists domains.
// PHP equivalent: Resend\Service\Domain::list.
func (s DomainsService) List(ctx context.Context, options ...ListOptions) (Collection[Domain], error) {
	return request[Collection[Domain]](ctx, s.t, http.MethodGet, route("domains"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates domains.
// PHP equivalent: Resend\Service\Domain::update.
func (s DomainsService) Update(ctx context.Context, id string, parameters Resource) (Domain, error) {
	return request[Domain](ctx, s.t, http.MethodPatch, route("domains/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes domains.
// PHP equivalent: Resend\Service\Domain::remove.
func (s DomainsService) Remove(ctx context.Context, id string) (Domain, error) {
	return request[Domain](ctx, s.t, http.MethodDelete, route("domains/%s", id), nil, nil, RequestOptions{})
}

// Verify requests verification of domains.
// PHP equivalent: Resend\Service\Domain::verify.
func (s DomainsService) Verify(ctx context.Context, domainID string, parameters ...Resource) (Domain, error) {
	return request[Domain](ctx, s.t, http.MethodPost, route("domains/%s/verify", domainID), nil, first(parameters), RequestOptions{})
}

// DomainsClaimsService manages a domain claim. Use the service on Client.
// PHP equivalent: Resend\Service\Domains\Claim.
type DomainsClaimsService struct {
	t *transport
}

// Get retrieves a domain claim.
// PHP equivalent: Resend\Service\Domains\Claim::get.
func (s DomainsClaimsService) Get(ctx context.Context, domainID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("domains/%s/claims", domainID), nil, nil, RequestOptions{})
}

// Create creates a domain claim.
// PHP equivalent: Resend\Service\Domains\Claim::create.
func (s DomainsClaimsService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("domains/claims"), nil, parameters, RequestOptions{})
}

// Verify requests verification of a domain claim.
// PHP equivalent: Resend\Service\Domains\Claim::verify.
func (s DomainsClaimsService) Verify(ctx context.Context, domainID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("domains/%s/claims/verify", domainID), nil, nil, RequestOptions{})
}

// DomainsForgeService manages Forge for a domain. Use the service on Client.
// PHP equivalent: Resend\Service\Domains\Forge.
type DomainsForgeService struct {
	t *transport
}

// Enable enables Forge for a domain.
// PHP equivalent: Resend\Service\Domains\Forge::enable.
func (s DomainsForgeService) Enable(ctx context.Context, domainID string, parameters ...Resource) (Domain, error) {
	return request[Domain](ctx, s.t, http.MethodPost, route("domains/%s/forge", domainID), nil, first(parameters), RequestOptions{})
}
