package resend

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Resource contains arbitrary API attributes, such as Resource{"name": "example"}.
// PHP equivalent: Resend\Resource.
type Resource map[string]any

// String returns the string attribute or the empty string. PHP equivalent: Resend\Resource::getAttribute.
func (r Resource) String(key string) string {
	value, _ := r[key].(string)
	return value
}

// Bool returns the boolean attribute and whether it exists with the requested type.
// PHP equivalent: Resend\Resource::getAttribute.
func (r Resource) Bool(key string) (bool, bool) {
	value, ok := r[key].(bool)
	return value, ok
}

// Number returns the JSON number without losing integer precision.
// PHP equivalent: Resend\Resource::getAttribute.
func (r Resource) Number(key string) (json.Number, bool) {
	value, ok := r[key].(json.Number)
	return value, ok
}

// Raw returns the full attribute map. PHP equivalent: Resend\Resource::getAttributes.
func (r Resource) Raw() map[string]any { return r }

// Collection contains the items and metadata of a list response. PHP equivalent: Resend\Collection.
type Collection[T any] struct {
	// Object identifies the response object. PHP equivalent: Resend\Collection::$object.
	Object string `json:"object,omitempty"`
	// Data contains the items, in API order. PHP equivalent: Resend\Collection::$data.
	Data []T `json:"data"`
	// HasMore reports whether pagination can continue. PHP equivalent: Resend\Collection::$has_more.
	HasMore bool `json:"has_more,omitempty"`
	// Raw contains every response attribute, including the list metadata. PHP equivalent: Resend\Collection::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the items and preserves the list metadata.
// PHP equivalent: Resend\Collection::from.
func (c *Collection[T]) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	var decoded Collection[T]
	if fields != nil {
		decoded.Raw = make(Resource, len(fields))
	}
	var dataKey string
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		value := fields[name]
		var attribute any
		switch {
		case strings.EqualFold(name, "data"):
			if dataKey != "" {
				return fmt.Errorf("ambiguous collection data field")
			}
			dataKey = name
			continue
		case strings.EqualFold(name, "object"):
			if err := decodeJSON(value, &decoded.Object); err != nil {
				return err
			}
		case strings.EqualFold(name, "has_more"):
			if err := decodeJSON(value, &decoded.HasMore); err != nil {
				return err
			}
		}
		if err := decodeJSON(value, &attribute); err != nil {
			return err
		}
		decoded.Raw[name] = attribute
	}
	if dataKey != "" {
		items, raw, err := decodeCollectionItems[T](fields[dataKey])
		if err != nil {
			return err
		}
		decoded.Data = items
		decoded.Raw[dataKey] = raw
	}
	*c = decoded
	return nil
}

func decodeCollectionItems[T any](data json.RawMessage) ([]T, any, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, nil, err
	}
	if entries == nil {
		return nil, nil, nil
	}
	items := make([]T, len(entries))
	raw := make([]any, len(entries))
	for i, entry := range entries {
		if err := decodeJSON(entry, &items[i]); err != nil {
			return nil, nil, err
		}
		if sanitized, ok := redactedCollectionRaw(items[i]); ok {
			raw[i] = sanitized
		} else {
			if err := decodeJSON(entry, &raw[i]); err != nil {
				return nil, nil, err
			}
		}
	}
	return items, raw, nil
}

func decodeModel(data []byte, target any, raw *Resource) error {
	if err := decodeJSON(data, target); err != nil {
		return err
	}
	return decodeJSON(data, raw)
}

func redactedCollectionRaw(value any) (any, bool) {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return nil, false
	}
	isCredentialType := func(t reflect.Type) bool {
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		return t == reflect.TypeFor[APIKey]() || t == reflect.TypeFor[Webhook]()
	}
	if !isCredentialType(v.Type()) {
		return nil, false
	}
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, true
		}
		v = v.Elem()
	}
	switch item := v.Interface().(type) {
	case APIKey:
		return item.Raw, true
	case Webhook:
		return item.Raw, true
	default:
		return nil, false
	}
}

// APIKey describes an API key record and protects its token in logs and serialized output.
// PHP equivalents: Resend\ApiKey and Resend\ValueObjects\ApiKey.
type APIKey struct {
	// ID is the API key identifier. PHP equivalent: Resend\ApiKey::$id.
	ID string `json:"id"`
	// Name is the API key name. PHP equivalent: Resend\ApiKey::$name.
	Name string `json:"name"`
	// CreatedAt is the time the key was created. PHP equivalent: Resend\ApiKey::$created_at.
	CreatedAt string `json:"created_at"`
	// Raw preserves the API key attributes with its token redacted. PHP equivalent: Resend\ApiKey::getAttributes.
	Raw Resource `json:"-"`

	token string
}

// Token returns the newly issued credential for explicit storage. PHP equivalent: Resend\ApiKey::$token.
func (k APIKey) Token() string { return k.token }

// UnmarshalJSON reads API key attributes, holding the token in private storage.
// PHP equivalent: Resend\ApiKey::from.
func (k *APIKey) UnmarshalJSON(data []byte) error {
	type wire APIKey
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	credential, err := takeCredential(decoded.Raw, "token")
	if err != nil {
		return err
	}
	decoded.token = credential
	*k = APIKey(decoded)
	return nil
}

func takeCredential(raw Resource, field string) (string, error) {
	var credential string
	var found, invalid bool
	for _, name := range slices.Sorted(maps.Keys(raw)) {
		if !strings.EqualFold(name, field) {
			continue
		}
		value := raw[name]
		raw[name] = redacted
		if value == nil {
			continue
		}
		token, ok := value.(string)
		if !ok {
			invalid = true
			continue
		}
		if name == field || !found {
			credential = token
			found = true
		}
	}
	if invalid {
		return "", fmt.Errorf("invalid %s: expected a string or null", field)
	}
	return credential, nil
}

// String returns "[REDACTED]".
func (APIKey) String() string { return redacted }

// GoString returns "[REDACTED]" for Go formatting.
func (APIKey) GoString() string { return redacted }

// Format writes "[REDACTED]" for every fmt verb.
func (APIKey) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, redacted) }

// LogValue gives structured loggers "[REDACTED]".
func (APIKey) LogValue() slog.Value { return slog.StringValue(redacted) }

// MarshalText encodes the key as "[REDACTED]".
func (APIKey) MarshalText() ([]byte, error) { return []byte(redacted), nil }

// MarshalJSON encodes the key as the JSON string "[REDACTED]".
func (APIKey) MarshalJSON() ([]byte, error) { return json.Marshal(redacted) }

// Email holds attributes returned by the API. PHP equivalent: Resend\Email.
type Email struct {
	// ID holds the id attribute. PHP equivalent: Resend\Email::$id.
	ID string `json:"id,omitempty"`
	// Object holds the object attribute. PHP equivalent: Resend\Email::$object.
	Object string `json:"object,omitempty"`
	// MessageID holds the message id attribute. PHP equivalent: Resend\Email::$message_id.
	MessageID string `json:"message_id,omitempty"`
	// From holds the from attribute. PHP equivalent: Resend\Email::$from.
	From string `json:"from,omitempty"`
	// To holds the to attribute. PHP equivalent: Resend\Email::$to.
	To []string `json:"to,omitempty"`
	// CC holds the cc attribute. PHP equivalent: Resend\Email::$cc.
	CC []string `json:"cc,omitempty"`
	// BCC holds the bcc attribute. PHP equivalent: Resend\Email::$bcc.
	BCC []string `json:"bcc,omitempty"`
	// ReplyTo holds the reply to attribute. PHP equivalent: Resend\Email::$reply_to.
	ReplyTo []string `json:"reply_to,omitempty"`
	// Subject holds the subject attribute. PHP equivalent: Resend\Email::$subject.
	Subject string `json:"subject,omitempty"`
	// HTML holds the html attribute. PHP equivalent: Resend\Email::$html.
	HTML string `json:"html,omitempty"`
	// Text holds the text attribute. PHP equivalent: Resend\Email::$text.
	Text string `json:"text,omitempty"`
	// CreatedAt holds the created at attribute. PHP equivalent: Resend\Email::$created_at.
	CreatedAt string `json:"created_at,omitempty"`
	// LastEvent holds the last event attribute. PHP equivalent: Resend\Email::$last_event.
	LastEvent string `json:"last_event,omitempty"`
	// ScheduledAt holds the scheduled at attribute. PHP equivalent: Resend\Email::$scheduled_at.
	ScheduledAt string `json:"scheduled_at,omitempty"`
	// URL holds the url attribute. PHP equivalent: Resend\Email::$url.
	URL string `json:"url,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Email::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Email::from.
func (r *Email) UnmarshalJSON(data []byte) error {
	type wire Email
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	*r = Email(decoded)
	return nil
}

// Domain holds attributes returned by the API. PHP equivalent: Resend\Domain.
type Domain struct {
	// ID holds the id attribute. PHP equivalent: Resend\Domain::$id.
	ID string `json:"id,omitempty"`
	// Object holds the object attribute. PHP equivalent: Resend\Domain::$object.
	Object string `json:"object,omitempty"`
	// Name holds the name attribute. PHP equivalent: Resend\Domain::$name.
	Name string `json:"name,omitempty"`
	// Status holds the status attribute. PHP equivalent: Resend\Domain::$status.
	Status string `json:"status,omitempty"`
	// CreatedAt holds the created at attribute. PHP equivalent: Resend\Domain::$created_at.
	CreatedAt string `json:"created_at,omitempty"`
	// Region holds the region attribute. PHP equivalent: Resend\Domain::$region.
	Region string `json:"region,omitempty"`
	// OpenTracking holds the open tracking attribute. PHP equivalent: Resend\Domain::$open_tracking.
	OpenTracking bool `json:"open_tracking,omitempty"`
	// ClickTracking holds the click tracking attribute. PHP equivalent: Resend\Domain::$click_tracking.
	ClickTracking bool `json:"click_tracking,omitempty"`
	// TrackingSubdomain holds the tracking subdomain attribute. PHP equivalent: Resend\Domain::$tracking_subdomain.
	TrackingSubdomain string `json:"tracking_subdomain,omitempty"`
	// Capabilities holds the capabilities attribute. PHP equivalent: Resend\Domain::$capabilities.
	Capabilities Resource `json:"capabilities,omitempty"`
	// Records holds the records attribute. PHP equivalent: Resend\Domain::$records.
	Records []Resource `json:"records,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Domain::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Domain::from.
func (r *Domain) UnmarshalJSON(data []byte) error {
	type wire Domain
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	*r = Domain(decoded)
	return nil
}

// Audience holds attributes returned by the API. PHP equivalent: Resend\Audience.
type Audience struct {
	// ID holds the id attribute. PHP equivalent: Resend\Audience::$id.
	ID string `json:"id,omitempty"`
	// Name holds the name attribute. PHP equivalent: Resend\Audience::$name.
	Name string `json:"name,omitempty"`
	// CreatedAt holds the created at attribute. PHP equivalent: Resend\Audience::$created_at.
	CreatedAt string `json:"created_at,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Audience::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Audience::from.
func (r *Audience) UnmarshalJSON(data []byte) error {
	type wire Audience
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	*r = Audience(decoded)
	return nil
}

// Contact holds attributes returned by the API. PHP equivalent: Resend\Contact.
type Contact struct {
	// ID holds the id attribute. PHP equivalent: Resend\Contact::$id.
	ID string `json:"id,omitempty"`
	// Email holds the email attribute. PHP equivalent: Resend\Contact::$email.
	Email string `json:"email,omitempty"`
	// FirstName holds the first name attribute. PHP equivalent: Resend\Contact::$first_name.
	FirstName string `json:"first_name,omitempty"`
	// LastName holds the last name attribute. PHP equivalent: Resend\Contact::$last_name.
	LastName string `json:"last_name,omitempty"`
	// Unsubscribed holds the unsubscribed attribute. PHP equivalent: Resend\Contact::$unsubscribed.
	Unsubscribed bool `json:"unsubscribed,omitempty"`
	// CreatedAt holds the created at attribute. PHP equivalent: Resend\Contact::$created_at.
	CreatedAt string `json:"created_at,omitempty"`
	// Properties holds the properties attribute. PHP equivalent: Resend\Contact::$properties.
	Properties Resource `json:"properties,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Contact::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Contact::from.
func (r *Contact) UnmarshalJSON(data []byte) error {
	type wire Contact
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	*r = Contact(decoded)
	return nil
}

// Broadcast holds attributes returned by the API. PHP equivalent: Resend\Broadcast.
type Broadcast struct {
	// ID holds the id attribute. PHP equivalent: Resend\Broadcast::$id.
	ID string `json:"id,omitempty"`
	// Name holds the name attribute. PHP equivalent: Resend\Broadcast::$name.
	Name string `json:"name,omitempty"`
	// Status holds the status attribute. PHP equivalent: Resend\Broadcast::$status.
	Status string `json:"status,omitempty"`
	// CreatedAt holds the created at attribute. PHP equivalent: Resend\Broadcast::$created_at.
	CreatedAt string `json:"created_at,omitempty"`
	// ScheduledAt holds the scheduled at attribute. PHP equivalent: Resend\Broadcast::$scheduled_at.
	ScheduledAt string `json:"scheduled_at,omitempty"`
	// SentAt holds the sent at attribute. PHP equivalent: Resend\Broadcast::$sent_at.
	SentAt string `json:"sent_at,omitempty"`
	// SegmentID holds the segment id attribute. PHP equivalent: Resend\Broadcast::$segment_id.
	SegmentID string `json:"segment_id,omitempty"`
	// AudienceID holds the audience id attribute. PHP equivalent: Resend\Broadcast::$audience_id.
	AudienceID string `json:"audience_id,omitempty"`
	// From holds the from attribute. PHP equivalent: Resend\Broadcast::$from.
	From string `json:"from,omitempty"`
	// Subject holds the subject attribute. PHP equivalent: Resend\Broadcast::$subject.
	Subject string `json:"subject,omitempty"`
	// ReplyTo holds the reply to attribute. PHP equivalent: Resend\Broadcast::$reply_to.
	ReplyTo []string `json:"reply_to,omitempty"`
	// HTML holds the html attribute. PHP equivalent: Resend\Broadcast::$html.
	HTML string `json:"html,omitempty"`
	// Text holds the text attribute. PHP equivalent: Resend\Broadcast::$text.
	Text string `json:"text,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Broadcast::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Broadcast::from.
func (r *Broadcast) UnmarshalJSON(data []byte) error {
	type wire Broadcast
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	*r = Broadcast(decoded)
	return nil
}

// Webhook holds attributes returned by the API. PHP equivalent: Resend\Webhook.
type Webhook struct {
	// ID holds the id attribute. PHP equivalent: Resend\Webhook::$id.
	ID string `json:"id,omitempty"`
	// Object holds the object attribute. PHP equivalent: Resend\Webhook::$object.
	Object string `json:"object,omitempty"`
	// CreatedAt holds the created at attribute. PHP equivalent: Resend\Webhook::$created_at.
	CreatedAt string `json:"created_at,omitempty"`
	// Status holds the status attribute. PHP equivalent: Resend\Webhook::$status.
	Status string `json:"status,omitempty"`
	// Endpoint holds the endpoint attribute. PHP equivalent: Resend\Webhook::$endpoint.
	Endpoint string `json:"endpoint,omitempty"`
	// Events holds the events attribute. PHP equivalent: Resend\Webhook::$events.
	Events []string `json:"events,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Webhook::getAttributes.
	Raw           Resource `json:"-"`
	signingSecret string
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Webhook::from.
func (r *Webhook) UnmarshalJSON(data []byte) error {
	type wire Webhook
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	credential, err := takeCredential(decoded.Raw, "signing_secret")
	if err != nil {
		return err
	}
	decoded.signingSecret = credential
	*r = Webhook(decoded)
	return nil
}

// EmailAttachment holds attributes returned by the API. PHP equivalent: Resend\Emails\Attachment.
type EmailAttachment struct {
	// ID holds the id attribute. PHP equivalent: Resend\Emails\Attachment::$id.
	ID string `json:"id,omitempty"`
	// Object holds the object attribute. PHP equivalent: Resend\Emails\Attachment::$object.
	Object string `json:"object,omitempty"`
	// Filename holds the filename attribute. PHP equivalent: Resend\Emails\Attachment::$filename.
	Filename string `json:"filename,omitempty"`
	// Size holds the size attribute. PHP equivalent: Resend\Emails\Attachment::$size.
	Size json.Number `json:"size,omitempty"`
	// ContentType holds the content type attribute. PHP equivalent: Resend\Emails\Attachment::$content_type.
	ContentType string `json:"content_type,omitempty"`
	// ContentDisposition holds the content disposition attribute. PHP equivalent: Resend\Emails\Attachment::$content_disposition.
	ContentDisposition string `json:"content_disposition,omitempty"`
	// ContentID holds the content id attribute. PHP equivalent: Resend\Emails\Attachment::$content_id.
	ContentID string `json:"content_id,omitempty"`
	// DownloadURL holds the download url attribute. PHP equivalent: Resend\Emails\Attachment::$download_url.
	DownloadURL string `json:"download_url,omitempty"`
	// ExpiresAt holds the expires at attribute. PHP equivalent: Resend\Emails\Attachment::$expires_at.
	ExpiresAt string `json:"expires_at,omitempty"`
	// Raw preserves the API attributes. PHP equivalent: Resend\Emails\Attachment::getAttributes.
	Raw Resource `json:"-"`
}

// UnmarshalJSON decodes the response and preserves unknown attributes.
// PHP equivalent: Resend\Emails\Attachment::from.
func (r *EmailAttachment) UnmarshalJSON(data []byte) error {
	type wire EmailAttachment
	var decoded wire
	if err := decodeModel(data, &decoded, &decoded.Raw); err != nil {
		return err
	}
	*r = EmailAttachment(decoded)
	return nil
}

// SigningSecret returns the issued secret for explicit storage or verification.
// PHP equivalent: Resend\Webhook::$signing_secret.
func (r Webhook) SigningSecret() string { return r.signingSecret }

// String returns a redacted description of the webhook.
func (Webhook) String() string { return "resend.Webhook(" + redacted + ")" }

// GoString returns a redacted Go representation of the webhook.
func (r Webhook) GoString() string { return r.String() }

// Format writes the webhook's redacted description for any fmt verb.
func (r Webhook) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, r.String()) }

// LogValue gives structured loggers the redacted description of the webhook.
func (r Webhook) LogValue() slog.Value { return slog.StringValue(r.String()) }
