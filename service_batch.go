// Source: resend/resend-php v1.20.0, Client.php and Service/ (MIT).

package resend

import (
	"context"
)

// BatchService manages a batch of emails. Use the service on Client.
// PHP equivalent: Resend\Service\Batch.
type BatchService struct {
	t *transport
}

// Create creates a batch of emails.
// PHP equivalent: Resend\Service\Batch::create.
func (s BatchService) Create(ctx context.Context, parameters []SendEmailRequest, options ...BatchOptions) (Collection[Email], error) {
	return sendBatch(ctx, s.t, parameters, first(options))
}

// Send sends a batch of emails.
// PHP equivalent: Resend\Service\Batch::send.
func (s BatchService) Send(ctx context.Context, parameters []SendEmailRequest, options ...BatchOptions) (Collection[Email], error) {
	return sendBatch(ctx, s.t, parameters, first(options))
}
