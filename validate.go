package resend

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/url"
	"strings"
	"unicode"
)

// SendEmailRequest describes an email to send. PHP equivalent: the parameters to Resend\Service\Email::send.
type SendEmailRequest struct {
	// From is the sender address. PHP equivalent: from.
	From string `json:"from,omitempty"`
	// To contains the primary recipients. PHP equivalent: to.
	To []string `json:"to,omitempty"`
	// CC contains the carbon-copy recipients. PHP equivalent: cc.
	CC []string `json:"cc,omitempty"`
	// BCC contains the blind carbon-copy recipients. PHP equivalent: bcc.
	BCC []string `json:"bcc,omitempty"`
	// ReplyTo contains the reply-to addresses. PHP equivalent: reply_to.
	ReplyTo []string `json:"reply_to,omitempty"`
	// Subject is the email subject. PHP equivalent: subject.
	Subject string `json:"subject,omitempty"`
	// HTML is the HTML body. PHP equivalent: html.
	HTML string `json:"html,omitempty"`
	// Text is the plain text body. PHP equivalent: text.
	Text string `json:"text,omitempty"`
	// ScheduledAt is the requested send time. PHP equivalent: scheduled_at.
	ScheduledAt string `json:"scheduled_at,omitempty"`
	// TopicID is the subscription topic identifier. PHP equivalent: topic_id.
	TopicID string `json:"topic_id,omitempty"`
	// Headers contains custom email headers. PHP equivalent: headers.
	Headers map[string]string `json:"headers,omitempty"`
	// Tags contains message tags. PHP equivalent: tags.
	Tags []Tag `json:"tags,omitempty"`
	// Attachments contains uploaded or remote attachments. PHP equivalent: attachments.
	Attachments []Attachment `json:"attachments,omitempty"`
	// Template provides a template ID and optional variables. PHP equivalent: template.
	Template Resource `json:"template,omitempty"`
	// Extra carries additional API fields. Typed fields take precedence when set.
	Extra Resource `json:"-"`
}

// Tag labels a message for tracking. PHP equivalent: the tags entries in Resend\Service\Email::send.
type Tag struct {
	// Name is the tag name. PHP equivalent: name.
	Name string `json:"name"`
	// Value is the tag value. PHP equivalent: value.
	Value string `json:"value"`
}

// Attachment describes an email attachment. PHP equivalent: the attachments entries in Resend\Service\Email::send.
type Attachment struct {
	// Filename is the attachment's display name, such as "report.pdf". PHP equivalent: filename.
	Filename string `json:"filename"`
	// Content is base64 data or raw text for text/calendar. PHP equivalent: content.
	Content string `json:"content,omitempty"`
	// ContentBytes holds raw bytes that the client encodes as base64. PHP equivalent: content.
	ContentBytes []byte `json:"-"`
	// Path is an HTTPS URL for a remote attachment. PHP equivalent: path.
	Path string `json:"path,omitempty"`
	// ContentType is the MIME media type. PHP equivalent: content_type.
	ContentType string `json:"content_type,omitempty"`
	// ContentID identifies an inline attachment. PHP equivalent: content_id.
	ContentID string `json:"content_id,omitempty"`
}

func hasHeaderControls(value string) bool { return strings.ContainsAny(value, "\r\n\x00") }

func validHeaderToken(name string) bool {
	return name != "" && strings.IndexFunc(name, func(r rune) bool {
		return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!#$%&'*+-.^_`|~", r)
	}) == -1
}

func validateID(id string) error {
	if strings.TrimSpace(id) == "" || id == "." || strings.Contains(id, "..") ||
		strings.ContainsAny(id, "/\\?#%") || strings.ContainsFunc(id, unicode.IsControl) {
		return fmt.Errorf("%w: unsafe resource ID", ErrInvalidArgument)
	}
	return nil
}

func validFilename(name string) bool {
	return strings.TrimSpace(name) != "" && !hasHeaderControls(name) &&
		!strings.ContainsAny(name, "/\\") && !strings.Contains(name, "..")
}

type attachmentBudget struct {
	raw  int64
	wire int64
}

func prepareAttachment(a Attachment, budget *attachmentBudget) (Attachment, error) {
	if !validFilename(a.Filename) ||
		strings.ContainsFunc(a.ContentID, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r) || r == '<' || r == '>'
		}) {
		return Attachment{}, ErrInvalidAttachment
	}
	var mediaType string
	if a.ContentType != "" {
		var err error
		mediaType, _, err = mime.ParseMediaType(a.ContentType)
		if err != nil || !strings.Contains(mediaType, "/") || hasHeaderControls(a.ContentType) {
			return Attachment{}, ErrInvalidAttachment
		}
	}
	if a.Path != "" {
		remote, err := url.Parse(a.Path)
		if err != nil || remote.Scheme != "https" || remote.Hostname() == "" || remote.User != nil ||
			strings.ContainsFunc(a.Path, unicode.IsControl) || strings.ContainsFunc(remote.Path, unicode.IsControl) {
			return Attachment{}, ErrInvalidAttachment
		}
	}
	if a.ContentBytes != nil {
		size := int64(len(a.ContentBytes))
		// Check the base64 expansion before allocating and avoid integer overflow.
		if size > budget.raw || size > (budget.wire/4)*3 {
			return Attachment{}, ErrAttachmentTooLarge
		}
		a.Content = base64.StdEncoding.EncodeToString(a.ContentBytes)
		a.ContentBytes = nil
		budget.raw -= size
	} else {
		size := int64(len(a.Content))
		if size > budget.wire {
			return Attachment{}, ErrAttachmentTooLarge
		}
		if mediaType != "text/calendar" {
			if hasHeaderControls(a.Content) {
				return Attachment{}, ErrInvalidAttachment
			}
			var err error
			size, err = io.Copy(io.Discard, base64.NewDecoder(base64.StdEncoding.Strict(), strings.NewReader(a.Content)))
			if err != nil {
				return Attachment{}, ErrInvalidAttachment
			}
		}
		if size > budget.raw {
			return Attachment{}, ErrAttachmentTooLarge
		}
		budget.raw -= size
	}
	budget.wire -= int64(len(a.Content))
	return a, nil
}

func prepareAttachments(items []Attachment, budget *attachmentBudget) ([]Attachment, error) {
	result := make([]Attachment, len(items))
	for i, attachment := range items {
		prepared, err := prepareAttachment(attachment, budget)
		if err != nil {
			return nil, err
		}
		result[i] = prepared
	}
	return result, nil
}

func prepareEmail(req SendEmailRequest, budget *attachmentBudget, key string) (Resource, error) {
	// Check and encode attachments before marshaling the rest of the request.
	fields := maps.Clone(req.Extra)
	if fields == nil {
		fields = Resource{}
	}
	if len(req.Attachments) != 0 {
		fields["attachments"] = req.Attachments
	}
	req.Attachments = nil
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot encode email: %s", ErrInvalidArgument, scrub(err.Error(), key))
	}
	var typed Resource
	if err := decodeJSON(data, &typed); err != nil {
		return nil, fmt.Errorf("%w: cannot encode email: %s", ErrInvalidArgument, scrub(err.Error(), key))
	}
	maps.Copy(fields, typed)
	return prepareEmailFields(fields, budget, key)
}

func prepareEmailFields(fields Resource, budget *attachmentBudget, key string) (Resource, error) {
	fields = maps.Clone(fields)
	attachmentValue, hasAttachments := fields["attachments"]
	delete(fields, "attachments")
	data, err := jsonBody(fields)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot encode email: %s", ErrInvalidArgument, scrub(err.Error(), key))
	}
	var normalized Resource
	if err := decodeJSON(data, &normalized); err != nil {
		return nil, fmt.Errorf("%w: cannot encode email: %s", ErrInvalidArgument, scrub(err.Error(), key))
	}
	if err := validateEmailHeaders(normalized); err != nil {
		return nil, err
	}
	if hasAttachments {
		updated, err := prepareAttachmentValue(attachmentValue, budget)
		if err != nil {
			return nil, err
		}
		normalized["attachments"] = updated
	}
	return normalized, nil
}

func prepareAttachmentValue(value any, budget *attachmentBudget) (any, error) {
	if value == nil {
		return nil, nil
	}
	if typed, ok := value.([]Attachment); ok {
		return prepareAttachments(typed, budget)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, ErrInvalidAttachment
	}
	var fields []Resource
	if err := decodeJSON(data, &fields); err != nil {
		return nil, ErrInvalidAttachment
	}
	for _, field := range fields {
		for _, attribute := range []string{"filename", "content", "path", "content_type", "content_id"} {
			if field[attribute] != nil {
				if _, ok := field[attribute].(string); !ok {
					return nil, ErrInvalidAttachment
				}
			}
		}
		attachment := Attachment{
			Filename: field.String("filename"), Content: field.String("content"), Path: field.String("path"),
			ContentType: field.String("content_type"), ContentID: field.String("content_id"),
		}
		if _, err := prepareAttachment(attachment, budget); err != nil {
			return nil, err
		}
	}
	return fields, nil
}

func validateEmailHeaders(fields Resource) error {
	for _, key := range []string{"from", "to", "cc", "bcc", "reply_to", "subject", "scheduled_at", "topic_id"} {
		if !validHeaderValues(fields[key]) {
			return fmt.Errorf("%w: %s", ErrHeaderInjection, key)
		}
	}
	if fields["headers"] != nil {
		headers, ok := fields["headers"].(map[string]any)
		if !ok {
			return fmt.Errorf("%w: headers must be an object", ErrInvalidArgument)
		}
		for name, value := range headers {
			if !validHeaderToken(name) || !validHeaderValues(value) {
				return fmt.Errorf("%w: custom headers", ErrHeaderInjection)
			}
			if _, ok := value.(string); !ok {
				return fmt.Errorf("%w: custom header value must be a string", ErrInvalidArgument)
			}
		}
	}
	if fields["tags"] != nil {
		tags, ok := fields["tags"].([]any)
		if !ok {
			return fmt.Errorf("%w: tags must be a list", ErrInvalidArgument)
		}
		for _, tag := range tags {
			entry, ok := tag.(map[string]any)
			if !ok {
				return fmt.Errorf("%w: tag must be an object", ErrInvalidArgument)
			}
			if !validHeaderValues(entry["name"]) || !validHeaderValues(entry["value"]) {
				return fmt.Errorf("%w: tags", ErrHeaderInjection)
			}
		}
	}
	return nil
}

func validHeaderValues(value any) bool {
	switch value := value.(type) {
	case nil:
		return true
	case string:
		return !hasHeaderControls(value)
	case []any:
		for _, entry := range value {
			if text, ok := entry.(string); !ok || hasHeaderControls(text) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
