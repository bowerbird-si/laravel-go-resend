// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// AutomationsService manages automations. Use the service on Client.
// PHP equivalent: Resend\Service\Automation.
type AutomationsService struct {
	t *transport

	// Runs provides the run endpoints. PHP equivalent: Resend\Service\Automation::$runs.
	Runs AutomationsRunsService
}

// Get retrieves automations.
// PHP equivalent: Resend\Service\Automation::get.
func (s AutomationsService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("automations/%s", id), nil, nil, RequestOptions{})
}

// Create creates automations.
// PHP equivalent: Resend\Service\Automation::create.
func (s AutomationsService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("automations"), nil, parameters, RequestOptions{})
}

// List lists automations.
// PHP equivalent: Resend\Service\Automation::list.
func (s AutomationsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("automations"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates automations.
// PHP equivalent: Resend\Service\Automation::update.
func (s AutomationsService) Update(ctx context.Context, id string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("automations/%s", id), nil, parameters, RequestOptions{})
}

// Remove removes automations.
// PHP equivalent: Resend\Service\Automation::remove.
func (s AutomationsService) Remove(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("automations/%s", id), nil, nil, RequestOptions{})
}

// Duplicate duplicates automations.
// PHP equivalent: Resend\Service\Automation::duplicate.
func (s AutomationsService) Duplicate(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("automations/%s/duplicate", id), nil, nil, RequestOptions{})
}

// Stop stops automations.
// PHP equivalent: Resend\Service\Automation::stop.
func (s AutomationsService) Stop(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("automations/%s/stop", id), nil, nil, RequestOptions{})
}

// AutomationsRunsService manages automation runs. Use the service on Client.
// PHP equivalent: Resend\Service\Automations\Run.
type AutomationsRunsService struct {
	t *transport
}

// Get retrieves automation runs.
// PHP equivalent: Resend\Service\Automations\Run::get.
func (s AutomationsRunsService) Get(ctx context.Context, automationID, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("automations/%s/runs/%s", automationID, id), nil, nil, RequestOptions{})
}

// List lists automation runs.
// PHP equivalent: Resend\Service\Automations\Run::list.
func (s AutomationsRunsService) List(ctx context.Context, automationID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("automations/%s/runs", automationID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}
