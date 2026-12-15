// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// InboxesService manages inboxes. Use the service on Client.
// PHP equivalent: Resend\Service\Inbox.
type InboxesService struct {
	t *transport

	// Agent provides the agent endpoints. PHP equivalent: Resend\Service\Inbox::$agent.
	Agent InboxesAgentService

	// Drafts provides the draft endpoints. PHP equivalent: Resend\Service\Inbox::$drafts.
	Drafts InboxesDraftsService

	// Labels provides the label endpoints. PHP equivalent: Resend\Service\Inbox::$labels.
	Labels InboxesLabelsService

	// Threads provides the thread endpoints. PHP equivalent: Resend\Service\Inbox::$threads.
	Threads InboxesThreadsService
}

// Get retrieves inboxes.
// PHP equivalent: Resend\Service\Inbox::get.
func (s InboxesService) Get(ctx context.Context, inboxID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("inboxes/%s", inboxID), nil, nil, RequestOptions{})
}

// Create creates inboxes.
// PHP equivalent: Resend\Service\Inbox::create.
func (s InboxesService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("inboxes"), nil, parameters, RequestOptions{})
}

// List lists inboxes.
// PHP equivalent: Resend\Service\Inbox::list.
func (s InboxesService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("inboxes"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates inboxes.
// PHP equivalent: Resend\Service\Inbox::update.
func (s InboxesService) Update(ctx context.Context, inboxID string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("inboxes/%s", inboxID), nil, parameters, RequestOptions{})
}

// Remove removes inboxes.
// PHP equivalent: Resend\Service\Inbox::remove.
func (s InboxesService) Remove(ctx context.Context, inboxID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("inboxes/%s", inboxID), nil, nil, RequestOptions{})
}

// Path returns the resource path for an inbox ID or email address.
// PHP equivalent: Resend\Service\Inbox::path.
func (s InboxesService) Path(idOrEmail string) (string, error) {
	path := route("inboxes/%s", idOrEmail)
	return path.value, path.err
}

// InboxesAgentService manages an inbox agent. Use the service on Client.
// PHP equivalent: Resend\Service\Inboxes\Agent.
type InboxesAgentService struct {
	t *transport
}

// Get retrieves an inbox agent.
// PHP equivalent: Resend\Service\Inboxes\Agent::get.
func (s InboxesAgentService) Get(ctx context.Context, inboxID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("inboxes/%s/agent", inboxID), nil, nil, RequestOptions{})
}

// Update updates an inbox agent.
// PHP equivalent: Resend\Service\Inboxes\Agent::update.
func (s InboxesAgentService) Update(ctx context.Context, inboxID string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("inboxes/%s/agent", inboxID), nil, parameters, RequestOptions{})
}

// InboxesDraftsService manages inbox drafts. Use the service on Client.
// PHP equivalent: Resend\Service\Inboxes\Draft.
type InboxesDraftsService struct {
	t *transport
}

// Get retrieves inbox drafts.
// PHP equivalent: Resend\Service\Inboxes\Draft::get.
func (s InboxesDraftsService) Get(ctx context.Context, inboxID, draftID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("inboxes/%s/drafts/%s", inboxID, draftID), nil, nil, RequestOptions{})
}

// List lists inbox drafts.
// PHP equivalent: Resend\Service\Inboxes\Draft::list.
func (s InboxesDraftsService) List(ctx context.Context, inboxID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("inboxes/%s/drafts", inboxID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Update updates inbox drafts.
// PHP equivalent: Resend\Service\Inboxes\Draft::update.
func (s InboxesDraftsService) Update(ctx context.Context, inboxID, draftID string, parameters Resource) (Resource, error) {
	return emailFieldsRequest[Resource](ctx, s.t, http.MethodPatch, route("inboxes/%s/drafts/%s", inboxID, draftID), parameters, RequestOptions{})
}

// Remove removes inbox drafts.
// PHP equivalent: Resend\Service\Inboxes\Draft::remove.
func (s InboxesDraftsService) Remove(ctx context.Context, inboxID, draftID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("inboxes/%s/drafts/%s", inboxID, draftID), nil, nil, RequestOptions{})
}

// Create creates inbox drafts.
// PHP equivalent: Resend\Service\Inboxes\Draft::create.
func (s InboxesDraftsService) Create(ctx context.Context, inboxID string, parameters Resource, options ...RequestOptions) (Resource, error) {
	return emailFieldsRequest[Resource](ctx, s.t, http.MethodPost, route("inboxes/%s/drafts", inboxID), parameters, first(options))
}

// Send sends an inbox draft. Pass nil for parameters to send it as saved.
// PHP equivalent: Resend\Service\Inboxes\Draft::send.
func (s InboxesDraftsService) Send(ctx context.Context, inboxID, draftID string, parameters Resource, options ...RequestOptions) (Email, error) {
	return emailFieldsRequest[Email](ctx, s.t, http.MethodPost, route("inboxes/%s/drafts/%s/send", inboxID, draftID), parameters, first(options))
}

// InboxesLabelsService manages inbox labels. Use the service on Client.
// PHP equivalent: Resend\Service\Inboxes\Label.
type InboxesLabelsService struct {
	t *transport
}

// Create creates inbox labels.
// PHP equivalent: Resend\Service\Inboxes\Label::create.
func (s InboxesLabelsService) Create(ctx context.Context, inboxID string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("inboxes/%s/labels", inboxID), nil, parameters, RequestOptions{})
}

// Update updates inbox labels.
// PHP equivalent: Resend\Service\Inboxes\Label::update.
func (s InboxesLabelsService) Update(ctx context.Context, inboxID, labelID string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("inboxes/%s/labels/%s", inboxID, labelID), nil, parameters, RequestOptions{})
}

// Remove removes inbox labels.
// PHP equivalent: Resend\Service\Inboxes\Label::remove.
func (s InboxesLabelsService) Remove(ctx context.Context, inboxID, labelID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("inboxes/%s/labels/%s", inboxID, labelID), nil, nil, RequestOptions{})
}

// List lists inbox labels.
// PHP equivalent: Resend\Service\Inboxes\Label::list.
func (s InboxesLabelsService) List(ctx context.Context, inboxID string) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("inboxes/%s/labels", inboxID), nil, nil, RequestOptions{})
}

// InboxesThreadsService manages inbox threads. Use the service on Client.
// PHP equivalent: Resend\Service\Inboxes\Thread.
type InboxesThreadsService struct {
	t *transport

	// Emails provides the email endpoints. PHP equivalent: Resend\Service\Inboxes\Thread::$emails.
	Emails InboxesThreadsEmailsService

	// Labels provides the label endpoints. PHP equivalent: Resend\Service\Inboxes\Thread::$labels.
	Labels InboxesThreadsLabelsService
}

// Get retrieves inbox threads.
// PHP equivalent: Resend\Service\Inboxes\Thread::get.
func (s InboxesThreadsService) Get(ctx context.Context, inboxID, threadID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("inboxes/%s/threads/%s", inboxID, threadID), nil, nil, RequestOptions{})
}

// Update updates inbox threads.
// PHP equivalent: Resend\Service\Inboxes\Thread::update.
func (s InboxesThreadsService) Update(ctx context.Context, inboxID, threadID string, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPatch, route("inboxes/%s/threads/%s", inboxID, threadID), nil, parameters, RequestOptions{})
}

// Remove removes inbox threads.
// PHP equivalent: Resend\Service\Inboxes\Thread::remove.
func (s InboxesThreadsService) Remove(ctx context.Context, inboxID, threadID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("inboxes/%s/threads/%s", inboxID, threadID), nil, nil, RequestOptions{})
}

// List lists inbox threads.
// PHP equivalent: Resend\Service\Inboxes\Thread::list.
func (s InboxesThreadsService) List(ctx context.Context, inboxID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("inboxes/%s/threads", inboxID), listQuery(first(options), queryComma, "folders", "labels", "read"), nil, RequestOptions{})
}

// Search searches inbox threads.
// PHP equivalent: Resend\Service\Inboxes\Thread::search.
func (s InboxesThreadsService) Search(ctx context.Context, inboxID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("inboxes/%s/threads/search", inboxID), listQuery(first(options), queryComma, "query", "from", "to", "cc", "bcc", "has_attachment", "start_date", "end_date", "folders", "labels", "read"), nil, RequestOptions{})
}

// InboxesThreadsEmailsService manages emails in an inbox thread. Use the service on Client.
// PHP equivalent: Resend\Service\Inboxes\Threads\Email.
type InboxesThreadsEmailsService struct {
	t *transport
}

// Get retrieves emails in an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Email::get.
func (s InboxesThreadsEmailsService) Get(ctx context.Context, inboxID, threadID, emailID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("inboxes/%s/threads/%s/emails/%s", inboxID, threadID, emailID), nil, nil, RequestOptions{})
}

// List lists emails in an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Email::list.
func (s InboxesThreadsEmailsService) List(ctx context.Context, inboxID, threadID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("inboxes/%s/threads/%s/emails", inboxID, threadID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Reply replies to emails in an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Email::reply.
func (s InboxesThreadsEmailsService) Reply(ctx context.Context, inboxID, threadID, emailID string, parameters Resource, options ...RequestOptions) (Email, error) {
	return emailFieldsRequest[Email](ctx, s.t, http.MethodPost, route("inboxes/%s/threads/%s/emails/%s/reply", inboxID, threadID, emailID), parameters, first(options))
}

// Forward forwards emails in an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Email::forward.
func (s InboxesThreadsEmailsService) Forward(ctx context.Context, inboxID, threadID, emailID string, parameters Resource, options ...RequestOptions) (Email, error) {
	return emailFieldsRequest[Email](ctx, s.t, http.MethodPost, route("inboxes/%s/threads/%s/emails/%s/forward", inboxID, threadID, emailID), parameters, first(options))
}

// InboxesThreadsLabelsService manages labels on an inbox thread. Use the service on Client.
// PHP equivalent: Resend\Service\Inboxes\Threads\Label.
type InboxesThreadsLabelsService struct {
	t *transport
}

// Add adds labels on an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Label::add.
func (s InboxesThreadsLabelsService) Add(ctx context.Context, inboxID, threadID string, parameters Resource) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodPost, route("inboxes/%s/threads/%s/labels", inboxID, threadID), nil, parameters, RequestOptions{})
}

// Set replaces labels on an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Label::set.
func (s InboxesThreadsLabelsService) Set(ctx context.Context, inboxID, threadID string, parameters Resource) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodPut, route("inboxes/%s/threads/%s/labels", inboxID, threadID), nil, parameters, RequestOptions{})
}

// Remove removes labels on an inbox thread.
// PHP equivalent: Resend\Service\Inboxes\Threads\Label::remove.
func (s InboxesThreadsLabelsService) Remove(ctx context.Context, inboxID, threadID, labelID string) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodDelete, route("inboxes/%s/threads/%s/labels/%s", inboxID, threadID, labelID), nil, nil, RequestOptions{})
}
