// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
	"net/http"
)

// EmailsService manages emails. Use the service on Client.
// PHP equivalent: Resend\Service\Email.
type EmailsService struct {
	t *transport

	// Attachments provides the attachment endpoints. PHP equivalent: Resend\Service\Email::$attachments.
	Attachments EmailsAttachmentsService

	// Receiving provides the receiving endpoints. PHP equivalent: Resend\Service\Email::$receiving.
	Receiving EmailsReceivingService
}

// Get retrieves emails.
// PHP equivalent: Resend\Service\Email::get.
func (s EmailsService) Get(ctx context.Context, id string) (Email, error) {
	return request[Email](ctx, s.t, http.MethodGet, route("emails/%s", id), nil, nil, RequestOptions{})
}

// List lists emails.
// PHP equivalent: Resend\Service\Email::list.
func (s EmailsService) List(ctx context.Context, options ...ListOptions) (Collection[Email], error) {
	return request[Collection[Email]](ctx, s.t, http.MethodGet, route("emails"), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// Create sends an outbound email.
// PHP equivalent: Resend\Service\Email::create.
func (s EmailsService) Create(ctx context.Context, parameters SendEmailRequest, options ...RequestOptions) (Email, error) {
	return sendEmail(ctx, s.t, parameters, first(options))
}

// Send sends an outbound email.
// PHP equivalent: Resend\Service\Email::send.
func (s EmailsService) Send(ctx context.Context, parameters SendEmailRequest, options ...RequestOptions) (Email, error) {
	return sendEmail(ctx, s.t, parameters, first(options))
}

// Update updates an outbound email.
// PHP equivalent: Resend\Service\Email::update.
func (s EmailsService) Update(ctx context.Context, id string, parameters Resource) (Email, error) {
	return emailFieldsRequest[Email](ctx, s.t, http.MethodPatch, route("emails/%s", id), parameters, RequestOptions{})
}

// Cancel cancels emails.
// PHP equivalent: Resend\Service\Email::cancel.
func (s EmailsService) Cancel(ctx context.Context, id string) (Email, error) {
	return request[Email](ctx, s.t, http.MethodPost, route("emails/%s/cancel", id), nil, nil, RequestOptions{})
}

// Share creates a shareable link for a sent or received email.
// PHP equivalent: Resend\Service\Email::share.
func (s EmailsService) Share(ctx context.Context, id string, parameters ...Resource) (Email, error) {
	return request[Email](ctx, s.t, http.MethodPost, route("emails/%s/share", id), nil, first(parameters), RequestOptions{})
}

// Metrics retrieves delivery and engagement metrics.
// PHP equivalent: Resend\Service\Email::metrics.
func (s EmailsService) Metrics(ctx context.Context, options ...ListOptions) (Resource, error) {
	return emailMetrics(ctx, s.t, first(options))
}

// EmailsAttachmentsService manages attachments of a sent email. Use the service on Client.
// PHP equivalent: Resend\Service\Emails\Attachment.
type EmailsAttachmentsService struct {
	t *transport
}

// Get retrieves attachments of a sent email.
// PHP equivalent: Resend\Service\Emails\Attachment::get.
func (s EmailsAttachmentsService) Get(ctx context.Context, emailID, id string) (EmailAttachment, error) {
	return request[EmailAttachment](ctx, s.t, http.MethodGet, route("emails/%s/attachments/%s", emailID, id), nil, nil, RequestOptions{})
}

// List lists attachments of a sent email.
// PHP equivalent: Resend\Service\Emails\Attachment::list.
func (s EmailsAttachmentsService) List(ctx context.Context, emailID string, options ...ListOptions) (Collection[EmailAttachment], error) {
	return request[Collection[EmailAttachment]](ctx, s.t, http.MethodGet, route("emails/%s/attachments", emailID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}

// EmailsReceivingService manages received emails. Use the service on Client.
// PHP equivalent: Resend\Service\Emails\Receiving.
type EmailsReceivingService struct {
	t *transport

	// Attachments provides the attachment endpoints. PHP equivalent: Resend\Service\Emails\Receiving::$attachments.
	Attachments EmailsReceivingAttachmentsService
}

// Get retrieves received emails.
// PHP equivalent: Resend\Service\Emails\Receiving::get.
func (s EmailsReceivingService) Get(ctx context.Context, id string) (Resource, error) {
	return request[Resource](ctx, s.t, http.MethodGet, route("emails/receiving/%s", id), nil, nil, RequestOptions{})
}

// List lists received emails.
// PHP equivalent: Resend\Service\Emails\Receiving::list.
func (s EmailsReceivingService) List(ctx context.Context, options ...ListOptions) (Collection[Resource], error) {
	return request[Collection[Resource]](ctx, s.t, http.MethodGet, route("emails/receiving"), listQuery(first(options), queryComma, "to", "start_date", "end_date"), nil, RequestOptions{})
}

// EmailsReceivingAttachmentsService manages attachments of a received email. Use the service on Client.
// PHP equivalent: Resend\Service\Emails\Receiving\Attachment.
type EmailsReceivingAttachmentsService struct {
	t *transport
}

// Get retrieves attachments of a received email.
// PHP equivalent: Resend\Service\Emails\Receiving\Attachment::get.
func (s EmailsReceivingAttachmentsService) Get(ctx context.Context, emailID, id string) (EmailAttachment, error) {
	return request[EmailAttachment](ctx, s.t, http.MethodGet, route("emails/receiving/%s/attachments/%s", emailID, id), nil, nil, RequestOptions{})
}

// List lists attachments of a received email.
// PHP equivalent: Resend\Service\Emails\Receiving\Attachment::list.
func (s EmailsReceivingAttachmentsService) List(ctx context.Context, emailID string, options ...ListOptions) (Collection[EmailAttachment], error) {
	return request[Collection[EmailAttachment]](ctx, s.t, http.MethodGet, route("emails/receiving/%s/attachments", emailID), listQuery(first(options), queryNormal), nil, RequestOptions{})
}
