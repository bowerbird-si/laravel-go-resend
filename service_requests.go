package resend

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

func emailFieldsRequest[T any](ctx context.Context, t *transport, method string, path requestPath, fields Resource, options RequestOptions) (T, error) {
	var zero T
	if t == nil {
		return zero, ErrInvalidArgument
	}
	budget := attachmentBudget{raw: t.maxAttachment, wire: t.maxAttachment}
	body, err := prepareEmailFields(fields, &budget, t.apiKey)
	if err != nil {
		return zero, err
	}
	return request[T](ctx, t, method, path, nil, body, options)
}

func sendEmail(ctx context.Context, t *transport, message SendEmailRequest, options RequestOptions) (Email, error) {
	if t == nil {
		return Email{}, ErrInvalidArgument
	}
	budget := attachmentBudget{raw: t.maxAttachment, wire: t.maxAttachment}
	body, err := prepareEmail(message, &budget, t.apiKey)
	if err != nil {
		return Email{}, err
	}
	sent, err := request[Email](ctx, t, http.MethodPost, route("emails"), nil, body, options)
	// The Laravel mail transport uses this provider diagnostic for logical rejections.
	if message := sent.Raw.String("message"); message != "" {
		sent.Raw["message"] = scrub(message, t.apiKey)
	}
	return sent, err
}

func sendBatch(ctx context.Context, t *transport, messages []SendEmailRequest, options BatchOptions) (Collection[Email], error) {
	if t == nil {
		return Collection[Email]{}, ErrInvalidArgument
	}
	budget := attachmentBudget{raw: t.maxAttachment, wire: t.maxAttachment}
	body := make([]Resource, len(messages))
	for i, message := range messages {
		var err error
		body[i], err = prepareEmail(message, &budget, t.apiKey)
		if err != nil {
			return Collection[Email]{}, fmt.Errorf("email %d: %w", i, err)
		}
	}
	validation := options.BatchValidation
	if validation == "" {
		validation = "strict"
	}
	headers := RequestOptions{IdempotencyKey: options.IdempotencyKey, batchValidation: validation}
	return request[Collection[Email]](ctx, t, http.MethodPost, route("emails/batch"), nil, body, headers)
}

func emailMetrics(ctx context.Context, t *transport, options ListOptions) (Resource, error) {
	fields := []string{"start_date", "end_date", "timezone", "granularity", "metrics", "dimensions", "domain_id", "email_id", "broadcast_id"}
	query := listQuery(options, queryMetrics, fields...)
	dimensions := strings.Split(query.Get("dimensions"), ",")
	if (slices.Contains(dimensions, "email") || query.Get("email_id") != "") &&
		(slices.Contains(dimensions, "broadcast") || query.Get("broadcast_id") != "") {
		return nil, fmt.Errorf("%w: email and broadcast metrics cannot be combined", ErrInvalidArgument)
	}
	for _, key := range []string{"domain_id", "email_id", "broadcast_id"} {
		if value := query.Get(key); value != "" {
			for id := range strings.SplitSeq(value, ",") {
				if err := validateID(id); err != nil {
					return nil, err
				}
			}
		}
	}
	return request[Resource](ctx, t, http.MethodGet, route("emails/metrics"), query, nil, RequestOptions{})
}

func listContacts(ctx context.Context, t *transport, options ListOptions) (Collection[Contact], error) {
	segment := options.SegmentID
	if segment == "" {
		segment = options.Query.String("segment_id")
	}
	path := route("contacts")
	if segment != "" {
		path = route("segments/%s/contacts", segment)
	}
	return request[Collection[Contact]](ctx, t, http.MethodGet, path, listQuery(options, queryNormal), nil, RequestOptions{})
}

func sendEvent(ctx context.Context, t *transport, parameters Resource, options RequestOptions) (Resource, error) {
	email := strings.TrimSpace(parameters.String("email"))
	contactID := parameters.String("contact_id")
	if (email == "") == (strings.TrimSpace(contactID) == "") {
		return nil, fmt.Errorf("%w: provide exactly one of email or contact_id", ErrInvalidArgument)
	}
	if contactID != "" && strings.TrimSpace(contactID) != "" {
		if err := validateID(contactID); err != nil {
			return nil, err
		}
	}
	return request[Resource](ctx, t, http.MethodPost, route("events/send"), nil, parameters, options)
}

func removeSuppressions(ctx context.Context, t *transport, parameters Resource) (Collection[Resource], error) {
	_, emails := parameters["emails"]
	_, ids := parameters["ids"]
	if emails == ids {
		return Collection[Resource]{}, fmt.Errorf("%w: provide exactly one of emails or ids", ErrInvalidArgument)
	}
	return request[Collection[Resource]](ctx, t, http.MethodPost, route("suppressions/batch/remove"), nil, parameters, RequestOptions{})
}
