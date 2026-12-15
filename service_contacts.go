// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// ContactsService manages contacts. Use the service on Client.
// PHP equivalent: Resend\Service\Contact.
type ContactsService struct {
	t *transport

	// Imports provides the import endpoints. PHP equivalent: Resend\Service\Contact::$imports.
	Imports ContactsImportsService

	// Segments provides the segment endpoints. PHP equivalent: Resend\Service\Contact::$segments.
	Segments ContactsSegmentsService

	// Topics provides the topic endpoints. PHP equivalent: Resend\Service\Contact::$topics.
	Topics ContactsTopicsService
}

// Get retrieves contacts.
// PHP equivalent: Resend\Service\Contact::get.
func (s ContactsService) Get(ctx context.Context, idOrEmail string) (Contact, error) {
	return request[Contact](ctx, s.t, http.MethodGet, route("contacts/%s", idOrEmail), nil, nil, RequestOptions{})
}

// Create creates contacts.
// PHP equivalent: Resend\Service\Contact::create.
func (s ContactsService) Create(ctx context.Context, parameters Resource) (Contact, error) {
	return request[Contact](ctx, s.t, http.MethodPost, route("contacts"), nil, parameters, RequestOptions{})
}

// Update updates contacts.
// PHP equivalent: Resend\Service\Contact::update.
func (s ContactsService) Update(ctx context.Context, idOrEmail string, parameters Resource) (Contact, error) {
	return request[Contact](ctx, s.t, http.MethodPatch, route("contacts/%s", idOrEmail), nil, parameters, RequestOptions{})
}

// Remove removes contacts.
// PHP equivalent: Resend\Service\Contact::remove.
func (s ContactsService) Remove(ctx context.Context, idOrEmail string) (Contact, error) {
	return request[Contact](ctx, s.t, http.MethodDelete, route("contacts/%s", idOrEmail), nil, nil, RequestOptions{})
}

// List lists contacts.
// PHP equivalent: Resend\Service\Contact::list.
func (s ContactsService) List(ctx context.Context, options ...ListOptions) (Collection[Contact], error) {
	return listContacts(ctx, s.t, first(options))
}

// ContactsImportsService manages contact imports. Use the service on Client.
// PHP equivalent: Resend\Service\Contacts\Import.
type ContactsImportsService struct {
	t *transport
}

// Get retrieves contact imports.
// PHP equivalent: Resend\Service\Contacts\Import::get.
func (s ContactsImportsService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("contacts/imports/%s", id), nil, nil, RequestOptions{})
}

// List lists contact imports.
// PHP equivalent: Resend\Service\Contacts\Import::list.
func (s ContactsImportsService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("contacts/imports"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Create creates contact imports.
// PHP equivalent: Resend\Service\Contacts\Import::create.
func (s ContactsImportsService) Create(ctx context.Context, parameters Resource) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("contacts/imports"), nil, multipartPayload(parameters), RequestOptions{})
}

// ContactsSegmentsService manages a contact’s segments. Use the service on Client.
// PHP equivalent: Resend\Service\Contacts\Segment.
type ContactsSegmentsService struct {
	t *transport
}

// List lists a contact’s segments.
// PHP equivalent: Resend\Service\Contacts\Segment::list.
func (s ContactsSegmentsService) List(ctx context.Context, contactID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("contacts/%s/segments", contactID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Remove removes a contact’s segments.
// PHP equivalent: Resend\Service\Contacts\Segment::remove.
func (s ContactsSegmentsService) Remove(ctx context.Context, contactID, segmentID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodDelete, route("contacts/%s/segments/%s", contactID, segmentID), nil, nil, RequestOptions{})
}

// Add adds a contact’s segments.
// PHP equivalent: Resend\Service\Contacts\Segment::add.
func (s ContactsSegmentsService) Add(ctx context.Context, contactID, segmentID string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodPost, route("contacts/%s/segments/%s", contactID, segmentID), nil, nil, RequestOptions{})
}

// ContactsTopicsService manages a contact’s topics. Use the service on Client.
// PHP equivalent: Resend\Service\Contacts\Topic.
type ContactsTopicsService struct {
	t *transport
}

// List lists a contact’s topics.
// PHP equivalent: Resend\Service\Contacts\Topic::list.
func (s ContactsTopicsService) List(ctx context.Context, contactID string, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("contacts/%s/topics", contactID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Get retrieves the topics for a contact.
// PHP equivalent: Resend\Service\Contacts\Topic::get.
func (s ContactsTopicsService) Get(ctx context.Context, contactID string) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("contacts/%s/topics", contactID), nil, nil, RequestOptions{})
}

// Update updates a contact’s subscription topics.
// PHP equivalent: Resend\Service\Contacts\Topic::update.
func (s ContactsTopicsService) Update(ctx context.Context, contactID string, topics []Resource) (Contact, error) {
	return request[Contact](ctx, s.t, http.MethodPatch, route("contacts/%s/topics", contactID), nil, topics, RequestOptions{})
}
