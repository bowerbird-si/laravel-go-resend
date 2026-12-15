// Source: resend/resend-php v1.20.0, Payload.php and Service/Service.php (MIT).

package resend

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

// ListOptions supplies pagination and endpoint-specific filters.
// PHP equivalent: Resend\ValueObjects\Transporter\Payload::list's options.
type ListOptions struct {
	// Limit sets the page size. PHP equivalent: the limit option.
	Limit int
	// After selects records after a cursor. PHP equivalent: the after option.
	After string
	// Before selects records before a cursor. PHP equivalent: the before option.
	Before string
	// Status filters by API status. PHP equivalent: the status option.
	Status string
	// Origin filters by API origin. PHP equivalent: the origin option.
	Origin string
	// SegmentID selects a segment on Contacts.List. PHP equivalent: the segment_id option.
	SegmentID string
	// Query supplies endpoint-specific filters, such as Resource{"read": false}.
	// PHP equivalent: the remaining named options in Payload::list.
	Query Resource
}

// RequestOptions supplies headers for a request. PHP equivalent: the options accepted by Payload::create.
type RequestOptions struct {
	// IdempotencyKey identifies safe retries of a mutation. PHP equivalent: the idempotency_key option.
	IdempotencyKey string

	batchValidation string
}

// BatchOptions supplies the headers for sending a batch. PHP equivalent: the options accepted by Resend\Service\Batch::create.
type BatchOptions struct {
	// IdempotencyKey identifies safe retries of the batch. PHP equivalent: the idempotency_key option.
	IdempotencyKey string
	// BatchValidation controls validation mode and defaults to "strict". PHP equivalent: the batch_validation option.
	BatchValidation string
}

func first[T any](items []T) T {
	if len(items) != 0 {
		return items[0]
	}
	var zero T
	return zero
}

type queryMode int

const (
	queryNormal queryMode = iota
	queryComma
	queryWebhookEvents
	queryMetrics
)

func listQuery(options ListOptions, mode queryMode, extra ...string) url.Values {
	allowed := extra
	switch mode {
	case queryWebhookEvents:
		allowed = []string{"limit", "after"}
	case queryMetrics:
	default:
		allowed = append([]string{"limit", "after", "before", "status", "origin"}, extra...)
	}
	typed := options.defaultFilters()
	query := make(url.Values)
	for _, key := range allowed {
		value := options.Query[key]
		if field, ok := typed[key]; ok {
			value = field
		}
		if value != nil {
			putQuery(query, key, value, mode)
		}
	}
	return query
}

func (o ListOptions) defaultFilters() Resource {
	fields := Resource{}
	if o.Limit != 0 {
		fields["limit"] = o.Limit
	}
	for key, value := range map[string]string{"after": o.After, "before": o.Before, "status": o.Status, "origin": o.Origin} {
		if value != "" {
			fields[key] = value
		}
	}
	return fields
}

func putQuery(query url.Values, key string, value any, mode queryMode) {
	kind := reflect.ValueOf(value)
	switch kind.Kind() {
	case reflect.Array, reflect.Slice:
		if mode == queryNormal || mode == queryWebhookEvents {
			for i := 0; i < kind.Len(); i++ {
				putQuery(query, key+"["+strconv.Itoa(i)+"]", kind.Index(i).Interface(), mode)
			}
		} else if kind.Len() != 0 || mode == queryComma {
			parts := make([]string, kind.Len())
			for i := range parts {
				parts[i] = phpScalar(kind.Index(i).Interface())
			}
			query.Set(key, strings.Join(parts, ","))
		}
	case reflect.Map:
		if mode == queryNormal || mode == queryWebhookEvents {
			for entry := kind.MapRange(); entry.Next(); {
				putQuery(query, key+"["+fmt.Sprint(entry.Key().Interface())+"]", entry.Value().Interface(), mode)
			}
		}
	case reflect.Bool:
		if mode == queryComma {
			query.Set(key, strconv.FormatBool(kind.Bool()))
		} else if kind.Bool() {
			query.Set(key, "1")
		} else {
			query.Set(key, "0")
		}
	case reflect.Invalid:
	default:
		if value := fmt.Sprint(value); value != "" || mode != queryMetrics {
			query.Set(key, value)
		}
	}
}

func phpScalar(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case bool:
		if v {
			return "1"
		}
		return ""
	default:
		return fmt.Sprint(v)
	}
}
