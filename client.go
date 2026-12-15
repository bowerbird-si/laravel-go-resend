package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const (
	// DefaultBaseURL is the Resend API origin. PHP equivalent: Resend::client.
	DefaultBaseURL = "https://api.resend.com/"
	// DefaultMaxResponseBytes is the maximum response body size in bytes.
	DefaultMaxResponseBytes = 10 << 20
	// DefaultMaxAttachmentBytes caps the combined attachment JSON and multipart bodies in bytes.
	DefaultMaxAttachmentBytes = 40 << 20

	redacted = "[REDACTED]"
)

// Option configures a client at construction. PHP equivalent: Resend::client configuration.
type Option func(*transport) error

// WithBaseURL overrides the API base URL, such as a proxy on example.test. PHP equivalent: Resend\ValueObjects\Transporter\BaseUri::from.
func WithBaseURL(baseURL string) Option {
	return func(t *transport) error {
		t.baseURL = baseURL
		return nil
	}
}

// WithHTTPClient supplies an HTTP client's transport, cookie jar and timeout. Redirects are refused.
// PHP equivalent: Resend\Transporters\HttpTransporter::__construct.
func WithHTTPClient(client *http.Client) Option {
	return func(t *transport) error {
		if client == nil {
			return fmt.Errorf("%w: HTTP client is nil", ErrInvalidArgument)
		}
		t.httpClient = *client
		return nil
	}
}

// WithUserAgent overrides the User-Agent header, for example "integration/1.0".
// PHP equivalent: Resend\ValueObjects\Transporter\Headers::withUserAgent.
func WithUserAgent(userAgent string) Option {
	return func(t *transport) error {
		if strings.TrimSpace(userAgent) == "" || strings.ContainsFunc(userAgent, unicode.IsControl) {
			return fmt.Errorf("%w: invalid user agent", ErrInvalidArgument)
		}
		t.userAgent = userAgent
		return nil
	}
}

// WithMaxResponseBytes sets a positive response body limit in bytes, such as 1 << 20.
// No PHP equivalent. This is a Go safety limit.
func WithMaxResponseBytes(limit int64) Option {
	return func(t *transport) error {
		if limit <= 0 {
			return fmt.Errorf("%w: response limit must be positive", ErrInvalidArgument)
		}
		t.maxResponse = limit
		return nil
	}
}

// WithMaxAttachmentBytes caps decoded attachment content, combined attachment JSON,
// and multipart bodies in bytes, for example 10 << 20.
// No PHP equivalent. This is a Go safety limit.
func WithMaxAttachmentBytes(limit int64) Option {
	return func(t *transport) error {
		if limit <= 0 {
			return fmt.Errorf("%w: attachment limit must be positive", ErrInvalidArgument)
		}
		t.maxAttachment = limit
		return nil
	}
}

// String returns a redacted printable representation of the client.
func (Client) String() string { return "resend.Client(" + redacted + ")" }

// GoString returns a redacted Go representation of the client.
func (c Client) GoString() string { return c.String() }

// Format writes the redacted representation for any fmt verb.
func (c Client) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, c.String()) }

// LogValue gives structured loggers the redacted representation of the client.
func (c Client) LogValue() slog.Value { return slog.StringValue(c.String()) }

// New constructs a framework-free Resend client. PHP equivalent: Resend::client.
// For example, use New with a key from the application's secret store.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" || strings.ContainsFunc(apiKey, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return nil, ErrInvalidAPIKey
	}
	t := &transport{
		apiKey: apiKey, baseURL: DefaultBaseURL, userAgent: "laravel-go-resend/" + Version,
		maxResponse: DefaultMaxResponseBytes, maxAttachment: DefaultMaxAttachmentBytes,
		httpClient: http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("%w: nil client option", ErrInvalidArgument)
		}
		if err := opt(t); err != nil {
			return nil, err
		}
	}
	var err error
	t.baseURL, err = normalizeBaseURL(t.baseURL)
	if err != nil {
		return nil, err
	}
	t.httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return ErrRedirectNotAllowed }
	return newClient(t), nil
}

// NewFromEnv constructs a client using RESEND_API_KEY and optional RESEND_BASE_URL.
// PHP equivalent: Resend::client with RESEND_BASE_URL from the environment.
func NewFromEnv(opts ...Option) (*Client, error) {
	options := append([]Option{WithBaseURL(os.Getenv("RESEND_BASE_URL"))}, opts...)
	return New(os.Getenv("RESEND_API_KEY"), options...)
}

func normalizeBaseURL(value string) (string, error) {
	if value == "" {
		return DefaultBaseURL, nil
	}
	if strings.ContainsFunc(value, unicode.IsControl) || strings.ContainsAny(value, "?#") {
		return "", ErrInvalidBaseURL
	}
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		if strings.Contains(value, ":/") {
			return "", ErrInvalidBaseURL
		}
		value = "https://" + value
	}
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsFunc(u.Path, unicode.IsControl) {
		return "", ErrInvalidBaseURL
	}
	if !strings.HasSuffix(value, "/") {
		value += "/"
	}
	return value, nil
}

type transport struct {
	apiKey        string
	baseURL       string
	userAgent     string
	httpClient    http.Client
	maxResponse   int64
	maxAttachment int64
}

func (t *transport) transportError(err error) error {
	if errors.Is(err, ErrRedirectNotAllowed) {
		return &TransportError{Cause: ErrRedirectNotAllowed}
	}
	// Retain classifications without retaining the original error or request URL.
	var op string
	var requestURLs []string
	for {
		var urlErr *url.Error
		if !errors.As(err, &urlErr) {
			break
		}
		if op == "" {
			op = urlErr.Op + ": "
		}
		requestURLs = append(requestURLs, urlErr.URL)
		err = urlErr.Err
	}
	message := err.Error()
	for _, target := range requestURLs {
		if target == "" {
			continue
		}
		message = strings.ReplaceAll(message, target, redacted)
		if decoded, err := url.PathUnescape(target); err == nil {
			message = strings.ReplaceAll(message, decoded, redacted)
		}
		if u, err := url.Parse(target); err == nil {
			for _, value := range []string{u.EscapedPath(), u.Path, u.RawQuery} {
				if value != "" && value != "/" {
					message = strings.ReplaceAll(message, value, redacted)
				}
			}
		}
	}
	message = scrub(op+message, t.apiKey)
	message = strings.ToValidUTF8(message[:min(len(message), 200)], "")
	for _, sentinel := range []error{context.Canceled, context.DeadlineExceeded, net.ErrClosed, io.EOF, io.ErrUnexpectedEOF} {
		if errors.Is(err, sentinel) {
			return &TransportError{Cause: fmt.Errorf("%s: %w", message, sentinel)}
		}
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return &TransportError{Cause: fmt.Errorf("%s: %w", message, errno)}
	}
	return &TransportError{Cause: errors.New(message)}
}

type requestPath struct {
	value string
	err   error
}

// route uses %s for dynamic path segments. Inbox IDs use PHP rawurlencode's
// smaller safe character set so email addresses appear as %40 in the URL.
func route(pattern string, ids ...string) requestPath {
	escaped := make([]any, len(ids))
	for i, id := range ids {
		if err := validateID(id); err != nil {
			return requestPath{err: err}
		}
		segment := url.PathEscape(id)
		if i == 0 && strings.HasPrefix(pattern, "inboxes/%s") {
			segment = strings.NewReplacer("@", "%40", "+", "%2B", ":", "%3A", "=", "%3D", "&", "%26", "$", "%24").Replace(segment)
		}
		escaped[i] = segment
	}
	return requestPath{value: fmt.Sprintf(pattern, escaped...)}
}

func decodeJSON(data []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	return d.Decode(dst)
}

func request[T any](ctx context.Context, t *transport, method string, path requestPath, query url.Values, body any, options RequestOptions) (T, error) {
	var zero T
	if path.err != nil {
		return zero, path.err
	}
	if t == nil || ctx == nil {
		return zero, fmt.Errorf("%w: client and context are required", ErrInvalidArgument)
	}
	if hasHeaderControls(options.IdempotencyKey) || hasHeaderControls(options.batchValidation) {
		return zero, ErrHeaderInjection
	}

	var buffer bytes.Buffer
	var contentType string
	if method == http.MethodPost || method == http.MethodPatch || method == http.MethodPut {
		if upload, ok := body.(multipartPayload); ok {
			var err error
			contentType, err = upload.write(&buffer, t.maxAttachment, t.apiKey)
			if err != nil {
				return zero, err
			}
		} else {
			contentType = "application/json"
			data, err := jsonBody(body)
			if err != nil {
				return zero, fmt.Errorf("%w: cannot encode JSON: %s", ErrInvalidArgument, scrub(err.Error(), t.apiKey))
			}
			buffer = *bytes.NewBuffer(data)
		}
	}
	target := t.baseURL + path.value
	if len(query) != 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, &buffer)
	if err != nil {
		return zero, t.transportError(err)
	}
	req.Header.Set("Authorization", "Bearer "+t.apiKey)
	req.Header.Set("User-Agent", t.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if options.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", options.IdempotencyKey)
	}
	if options.batchValidation != "" {
		req.Header.Set("X-Batch-Validation", options.batchValidation)
	}
	resp, err := t.httpClient.Do(req)
	if err != nil {
		return zero, t.transportError(err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, min(t.maxResponse, math.MaxInt64-1)+1))
	if int64(len(data)) > t.maxResponse {
		return zero, ErrResponseTooLarge
	}
	if err != nil {
		return zero, t.transportError(err)
	}
	contentType = resp.Header.Get("Content-Type")
	segment, _, _ := strings.Cut(path.value, "/")
	omitBody := segment == "api-keys" || segment == "webhooks" || credentialResponseType(reflect.TypeFor[T]())
	if err := parseResponse(resp.StatusCode, contentType, data, t.apiKey, omitBody); err != nil {
		return zero, err
	}

	var result T
	if len(bytes.TrimSpace(data)) == 0 || bytes.TrimSpace(data)[0] != '{' {
		return zero, responseError(resp.StatusCode, contentType, data, "expected a JSON object", t.apiKey, omitBody)
	}
	if err := decodeJSON(data, &result); err != nil {
		return zero, responseError(resp.StatusCode, contentType, data, err.Error(), t.apiKey, omitBody)
	}
	return result, nil
}

func jsonBody(body any) ([]byte, error) {
	if body == nil {
		return []byte("{}"), nil
	}
	value := reflect.ValueOf(body)
	if value.Kind() == reflect.Map && value.IsNil() {
		return []byte("{}"), nil
	}
	if value.Kind() == reflect.Slice && value.Len() == 0 {
		return []byte("{}"), nil
	}
	return json.Marshal(body)
}

func credentialResponseType(typ reflect.Type) bool {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch typ {
	case reflect.TypeFor[APIKey](), reflect.TypeFor[Webhook](),
		reflect.TypeFor[Collection[APIKey]](), reflect.TypeFor[Collection[Webhook]](),
		reflect.TypeFor[Collection[*APIKey]](), reflect.TypeFor[Collection[*Webhook]]():
		return true
	default:
		return false
	}
}
