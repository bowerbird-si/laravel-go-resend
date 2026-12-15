package resend_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	resend "github.com/bowerbird-si/laravel-go-resend"
)

type clientRequestsFixture struct {
	Schema       int                  `json:"schema"`
	BaseURICases []baseURICaseFixture `json:"base_uri_cases"`
	Cases        []requestCaseFixture `json:"cases"`
}

type baseURICaseFixture struct {
	ID         string `json:"id"`
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
}

type requestCaseFixture struct {
	ID        string           `json:"id"`
	Service   string           `json:"service"`
	Method    string           `json:"method"`
	Args      []any            `json:"args"`
	Request   *capturedFixture `json:"request"`
	Exception *errorSpec       `json:"error"`
}

type capturedFixture struct {
	Method         string                 `json:"method"`
	Path           string                 `json:"path"`
	Query          string                 `json:"query"`
	Headers        map[string]string      `json:"headers"`
	Body           any                    `json:"body"`
	MultipartParts []multipartPartFixture `json:"multipart_parts"`
}

type multipartPartFixture struct {
	Name     string `json:"name"`
	Contents string `json:"contents"`
	Filename string `json:"filename"`
}

type errorSpec struct {
	Class        string `json:"class"`
	Message      string `json:"message"`
	ErrorType    string `json:"error_type"`
	ErrorMessage string `json:"error_message"`
	ErrorCode    int    `json:"error_code"`
}

type clientErrorsFixture struct {
	Schema int                `json:"schema"`
	Cases  []errorCaseFixture `json:"cases"`
}

type errorCaseFixture struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Input     errorCaseInput `json:"input"`
	Exception errorSpec      `json:"exception"`
}

type errorCaseInput struct {
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Body        string `json:"body"`
	Resource    string `json:"resource"`
	IDArg       string `json:"id_arg"`
}

type webhookFixtureFile struct {
	Schema int                  `json:"schema"`
	Now    int64                `json:"now"`
	Cases  []webhookCaseFixture `json:"cases"`
}

type webhookCaseFixture struct {
	ID        string            `json:"id"`
	Now       int64             `json:"now"`
	Secret    string            `json:"secret"`
	Tolerance int64             `json:"tolerance"`
	Headers   map[string]string `json:"headers"`
	Payload   string            `json:"payload"`
	Verified  bool              `json:"verified"`
	Error     *string           `json:"error"`
}

func loadFixture[T any](t *testing.T, name string) T {
	t.Helper()
	path := filepath.Join("testdata", "conformance", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var out T
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("decode fixture %s: %v", path, err)
	}
	return out
}

func TestConformanceBaseURI(t *testing.T) {
	fixture := loadFixture[clientRequestsFixture](t, "client-requests.json")
	if len(fixture.BaseURICases) != 4 {
		t.Fatalf("got %d base_uri cases, want 4", len(fixture.BaseURICases))
	}

	for _, tc := range fixture.BaseURICases {
		t.Run(tc.ID, func(t *testing.T) {
			var capturedURL string
			rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				capturedURL = req.URL.String()
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":"em_1"}`)),
				}, nil
			})
			client, err := resend.New("re_test_key",
				resend.WithBaseURL(tc.Input),
				resend.WithHTTPClient(&http.Client{Transport: rt}),
			)
			if err != nil {
				t.Fatalf("New(WithBaseURL(%q)): %v", tc.Input, err)
			}
			if _, err := client.Usage.Get(context.Background()); err != nil {
				t.Fatalf("Usage.Get: %v", err)
			}
			want := tc.Normalized + "usage"
			if capturedURL != want {
				t.Fatalf("request URL = %q, want %q", capturedURL, want)
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestConformanceClientErrors(t *testing.T) {
	fixture := loadFixture[clientErrorsFixture](t, "client-errors.json")
	if len(fixture.Cases) != 9 {
		t.Fatalf("got %d error cases, want 9", len(fixture.Cases))
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			if tc.Kind == "empty_id" {
				client, err := resend.New("re_test_key")
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				_, err = client.Emails.Get(context.Background(), tc.Input.IDArg)
				if !errors.Is(err, resend.ErrInvalidArgument) {
					t.Fatalf("got error %v, want ErrInvalidArgument", err)
				}
				return
			}

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.Input.ContentType)
				w.WriteHeader(tc.Input.Status)
				_, _ = io.WriteString(w, tc.Input.Body)
			}))
			defer srv.Close()

			client, err := resend.New("re_test_key", resend.WithBaseURL(srv.URL))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			_, err = client.Emails.Get(context.Background(), "em_01")
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.ID)
			}

			switch tc.Exception.Class {
			case `Resend\Exceptions\ErrorException`:
				var apiErr *resend.APIError
				if !errors.As(err, &apiErr) {
					t.Fatalf("got %T (%v), want *resend.APIError", err, err)
				}
				if apiErr.Name != tc.Exception.ErrorType {
					t.Errorf("APIError.Name = %q, want %q", apiErr.Name, tc.Exception.ErrorType)
				}
				if apiErr.Message != tc.Exception.ErrorMessage {
					t.Errorf("APIError.Message = %q, want %q", apiErr.Message, tc.Exception.ErrorMessage)
				}
				if apiErr.StatusCode != tc.Exception.ErrorCode {
					t.Errorf("APIError.StatusCode = %d, want %d", apiErr.StatusCode, tc.Exception.ErrorCode)
				}
			case `Resend\Exceptions\UnserializableResponse`:
				var unsErr *resend.UnserializableResponseError
				if !errors.As(err, &unsErr) {
					t.Fatalf("got %T (%v), want *resend.UnserializableResponseError", err, err)
				}
				if !errors.Is(err, resend.ErrUnserializableResponse) {
					t.Errorf("error %v does not unwrap to ErrUnserializableResponse", err)
				}
			default:
				t.Fatalf("unexpected fixture exception class %q", tc.Exception.Class)
			}
		})
	}
}

func TestConformanceWebhookSignature(t *testing.T) {
	fixture := loadFixture[webhookFixtureFile](t, "webhook-signature.json")
	if len(fixture.Cases) != 18 {
		t.Fatalf("got %d webhook cases, want 18", len(fixture.Cases))
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			verifier, err := resend.NewWebhookVerifier(
				tc.Secret,
				resend.WithWebhookTolerance(time.Duration(tc.Tolerance)*time.Second),
				resend.WithWebhookClock(func() time.Time { return time.Unix(tc.Now, 0) }),
			)
			if err != nil {
				t.Fatalf("NewWebhookVerifier: %v", err)
			}
			err = verifier.VerifyMap([]byte(tc.Payload), tc.Headers)
			if tc.Verified {
				if err != nil {
					t.Fatalf("VerifyMap failed: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("VerifyMap succeeded, want error %q", *tc.Error)
			}
			if !errors.Is(err, resend.ErrWebhookVerification) {
				t.Fatalf("error %v does not match ErrWebhookVerification", err)
			}
			if tc.Error != nil {
				switch *tc.Error {
				case "Missing required headers":
					if !errors.Is(err, resend.ErrMissingWebhookHeaders) {
						t.Errorf("got %v, want ErrMissingWebhookHeaders", err)
					}
				case "Invalid timestamp":
					if !errors.Is(err, resend.ErrInvalidWebhookTimestamp) {
						t.Errorf("got %v, want ErrInvalidWebhookTimestamp", err)
					}
				case "Message timestamp too old":
					if !errors.Is(err, resend.ErrWebhookTimestampTooOld) {
						t.Errorf("got %v, want ErrWebhookTimestampTooOld", err)
					}
				case "Message timestamp too new":
					if !errors.Is(err, resend.ErrWebhookTimestampTooNew) {
						t.Errorf("got %v, want ErrWebhookTimestampTooNew", err)
					}
				case "No signatures found matching the expected signature":
					if !errors.Is(err, resend.ErrWebhookSignatureMismatch) {
						t.Errorf("got %v, want ErrWebhookSignatureMismatch", err)
					}
				default:
					t.Fatalf("unexpected fixture webhook error %q", *tc.Error)
				}
			}
		})
	}
}

func TestConformanceClientRequests(t *testing.T) {
	fixture := loadFixture[clientRequestsFixture](t, "client-requests.json")
	if len(fixture.Cases) != 146 {
		t.Fatalf("got %d client request cases, want 146", len(fixture.Cases))
	}

	const testAPIKey = "re_conformance_test_key"

	for _, tc := range fixture.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var gotMethod, gotEscapedPath, gotRawQuery string
			var gotHeaders http.Header
			var gotBody []byte
			called := false

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				gotMethod = r.Method
				gotEscapedPath = r.URL.EscapedPath()
				gotRawQuery = r.URL.RawQuery
				gotHeaders = r.Header.Clone()
				var err error
				gotBody, err = io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read request body: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				if strings.HasSuffix(r.URL.Path, "/batch") ||
					strings.HasSuffix(r.URL.Path, "/batch/add") ||
					strings.HasSuffix(r.URL.Path, "/batch/remove") ||
					r.Method == http.MethodGet && !isSingleResourceGet(tc.Service, tc.Method) ||
					(tc.Service == "inboxes.threads.labels") ||
					(tc.Service == "contacts.topics" && tc.Method == "get") {
					_, _ = io.WriteString(w, `{"object":"list","data":[],"has_more":false}`)
					return
				}
				_, _ = io.WriteString(w, `{"id":"res_01","object":"ok"}`)
			}))
			defer srv.Close()

			client, err := resend.New(testAPIKey, resend.WithBaseURL(srv.URL))
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			callErr := dispatchConformanceCase(context.Background(), client, tc)
			if tc.Exception != nil {
				if callErr == nil {
					t.Fatalf("expected error %q, got nil", tc.Exception.Message)
				}
				if !errors.Is(callErr, resend.ErrInvalidArgument) {
					t.Fatalf("got error %v, want ErrInvalidArgument", callErr)
				}
				if called {
					t.Fatalf("expected validation failure before HTTP request")
				}
				return
			}
			if callErr != nil {
				t.Fatalf("dispatch %s.%s failed: %v", tc.Service, tc.Method, callErr)
			}
			if !called {
				t.Fatalf("expected HTTP request for %s.%s", tc.Service, tc.Method)
			}
			want := tc.Request
			if gotMethod != want.Method {
				t.Errorf("method = %q, want %q", gotMethod, want.Method)
			}
			if gotEscapedPath != want.Path {
				t.Errorf("path = %q, want %q", gotEscapedPath, want.Path)
			}
			wantQuery, err := url.ParseQuery(want.Query)
			if err != nil {
				t.Fatalf("parse want query %q: %v", want.Query, err)
			}
			gotQuery, err := url.ParseQuery(gotRawQuery)
			if err != nil {
				t.Fatalf("parse got query %q: %v", gotRawQuery, err)
			}
			if !reflect.DeepEqual(gotQuery, wantQuery) {
				t.Errorf("query = %v (raw %q), want %v (raw %q)", gotQuery, gotRawQuery, wantQuery, want.Query)
			}

			// Verify headers (Authorization, Content-Type, Idempotency-Key, x-batch-validation, User-Agent presence).
			if gotAuth := gotHeaders.Get("Authorization"); gotAuth != "Bearer "+testAPIKey {
				t.Errorf("Authorization = %q, want Bearer <key>", gotAuth)
			}
			if gotUA := gotHeaders.Get("User-Agent"); gotUA == "" {
				t.Errorf("User-Agent header missing")
			}
			for hk, hv := range want.Headers {
				switch strings.ToLower(hk) {
				case "authorization", "user-agent":
					continue
				case "content-type":
					gotCT := gotHeaders.Get("Content-Type")
					if strings.HasPrefix(hv, "multipart/form-data;") {
						if !strings.HasPrefix(gotCT, "multipart/form-data; boundary=") {
							t.Errorf("Content-Type = %q, want multipart/form-data with boundary", gotCT)
						}
					} else if gotCT != hv {
						t.Errorf("Content-Type = %q, want %q", gotCT, hv)
					}
				default:
					if gotVal := gotHeaders.Get(hk); gotVal != hv {
						t.Errorf("header %q = %q, want %q", hk, gotVal, hv)
					}
				}
			}

			// Verify multipart parts or JSON body.
			if len(want.MultipartParts) > 0 {
				_, params, err := mime.ParseMediaType(gotHeaders.Get("Content-Type"))
				if err != nil {
					t.Fatalf("parse multipart Content-Type: %v", err)
				}
				mr := multipart.NewReader(bytes.NewReader(gotBody), params["boundary"])
				gotParts := map[string]multipartPartFixture{}
				for {
					p, err := mr.NextPart()
					if errors.Is(err, io.EOF) {
						break
					}
					if err != nil {
						t.Fatalf("read multipart part: %v", err)
					}
					data, err := io.ReadAll(p)
					if err != nil {
						t.Fatalf("read part body: %v", err)
					}
					gotParts[p.FormName()] = multipartPartFixture{
						Name:     p.FormName(),
						Contents: string(data),
						Filename: p.FileName(),
					}
				}
				for _, wp := range want.MultipartParts {
					gp, ok := gotParts[wp.Name]
					if !ok {
						t.Errorf("missing multipart part %q", wp.Name)
						continue
					}
					if gp.Contents != wp.Contents {
						t.Errorf("multipart part %q contents = %q, want %q", wp.Name, gp.Contents, wp.Contents)
					}
					if wp.Filename != "" && gp.Filename != wp.Filename {
						t.Errorf("multipart part %q filename = %q, want %q", wp.Name, gp.Filename, wp.Filename)
					}
				}
			} else if want.Body != nil {
				var gotJSON any
				dec := json.NewDecoder(bytes.NewReader(gotBody))
				dec.UseNumber()
				if err := dec.Decode(&gotJSON); err != nil {
					t.Fatalf("decode got JSON body %q: %v", string(gotBody), err)
				}
				// Note: PHP encodes empty array [] as {} on the wire, whereas fixture json_decode may represent empty object as [].
				wantNorm := normalizeFixtureBody(want.Body)
				gotNorm := normalizeFixtureBody(gotJSON)
				if !reflect.DeepEqual(gotNorm, wantNorm) {
					t.Errorf("body = %#v, want %#v", gotNorm, wantNorm)
				}
			}
		})
	}
}

func normalizeFixtureBody(v any) any {
	switch x := v.(type) {
	case []any:
		if len(x) == 0 {
			return map[string]any{}
		}
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = normalizeFixtureBody(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			// Normalize single-string reply_to to single-element array for typed SendEmailRequest comparison.
			if k == "reply_to" {
				if s, ok := val.(string); ok {
					out[k] = []any{s}
					continue
				}
			}
			out[k] = normalizeFixtureBody(val)
		}
		return out
	default:
		return v
	}
}

func isSingleResourceGet(service, method string) bool {
	if method == "get" && !(service == "contacts.topics") {
		return true
	}
	if service == "emails" && method == "metrics" {
		return true
	}
	if service == "usage" && method == "get" {
		return true
	}
	return false
}

func argStr(args []any, i int) string {
	if i >= len(args) {
		return ""
	}
	s, _ := args[i].(string)
	return s
}

func argRes(args []any, i int) resend.Resource {
	if i >= len(args) || args[i] == nil {
		return resend.Resource{}
	}
	m, ok := args[i].(map[string]any)
	if !ok {
		return resend.Resource{}
	}
	out := make(resend.Resource, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func argListOpts(args []any, i int) []resend.ListOptions {
	if i >= len(args) || args[i] == nil {
		return nil
	}
	m, ok := args[i].(map[string]any)
	if !ok || len(m) == 0 {
		return nil
	}
	return []resend.ListOptions{{Query: resend.Resource(m)}}
}

func argReqOpts(args []any, i int) []resend.RequestOptions {
	if i >= len(args) || args[i] == nil {
		return nil
	}
	m, ok := args[i].(map[string]any)
	if !ok {
		return nil
	}
	var opts resend.RequestOptions
	if k, ok := m["idempotency_key"].(string); ok {
		opts.IdempotencyKey = k
	}
	return []resend.RequestOptions{opts}
}

func argBatchOpts(args []any, i int) []resend.BatchOptions {
	if i >= len(args) || args[i] == nil {
		return nil
	}
	m, ok := args[i].(map[string]any)
	if !ok {
		return nil
	}
	var opts resend.BatchOptions
	if k, ok := m["idempotency_key"].(string); ok {
		opts.IdempotencyKey = k
	}
	if bv, ok := m["batch_validation"].(string); ok {
		opts.BatchValidation = bv
	}
	return []resend.BatchOptions{opts}
}

func toSendEmailRequest(m map[string]any) resend.SendEmailRequest {
	var req resend.SendEmailRequest
	if s, ok := m["from"].(string); ok {
		req.From = s
	}
	if s, ok := m["subject"].(string); ok {
		req.Subject = s
	}
	if s, ok := m["html"].(string); ok {
		req.HTML = s
	}
	if s, ok := m["text"].(string); ok {
		req.Text = s
	}
	if s, ok := m["scheduled_at"].(string); ok {
		req.ScheduledAt = s
	}
	if s, ok := m["topic_id"].(string); ok {
		req.TopicID = s
	}
	req.To = toStrings(m["to"])
	req.CC = toStrings(m["cc"])
	req.BCC = toStrings(m["bcc"])
	req.ReplyTo = toStrings(m["reply_to"])
	if h, ok := m["headers"].(map[string]any); ok {
		req.Headers = make(map[string]string, len(h))
		for k, v := range h {
			if s, ok := v.(string); ok {
				req.Headers[k] = s
			}
		}
	}
	if tags, ok := m["tags"].([]any); ok {
		for _, item := range tags {
			if tm, ok := item.(map[string]any); ok {
				n, _ := tm["name"].(string)
				v, _ := tm["value"].(string)
				req.Tags = append(req.Tags, resend.Tag{Name: n, Value: v})
			}
		}
	}
	if atts, ok := m["attachments"].([]any); ok {
		for _, item := range atts {
			if am, ok := item.(map[string]any); ok {
				var att resend.Attachment
				att.Filename, _ = am["filename"].(string)
				att.Content, _ = am["content"].(string)
				att.Path, _ = am["path"].(string)
				att.ContentType, _ = am["content_type"].(string)
				att.ContentID, _ = am["content_id"].(string)
				req.Attachments = append(req.Attachments, att)
			}
		}
	}
	return req
}

func toStrings(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func dispatchConformanceCase(ctx context.Context, c *resend.Client, tc requestCaseFixture) error {
	args := tc.Args
	switch tc.Service {
	case "emails":
		switch tc.Method {
		case "send":
			_, err := c.Emails.Send(ctx, toSendEmailRequest(argRes(args, 0)), argReqOpts(args, 1)...)
			return err
		case "create":
			_, err := c.Emails.Create(ctx, toSendEmailRequest(argRes(args, 0)), argReqOpts(args, 1)...)
			return err
		case "get":
			_, err := c.Emails.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Emails.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Emails.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "cancel":
			_, err := c.Emails.Cancel(ctx, argStr(args, 0))
			return err
		case "share":
			if len(args) > 1 {
				_, err := c.Emails.Share(ctx, argStr(args, 0), argRes(args, 1))
				return err
			}
			_, err := c.Emails.Share(ctx, argStr(args, 0))
			return err
		case "metrics":
			_, err := c.Emails.Metrics(ctx, argListOpts(args, 0)...)
			return err
		}
	case "emails.attachments":
		switch tc.Method {
		case "get":
			_, err := c.Emails.Attachments.Get(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "list":
			_, err := c.Emails.Attachments.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		}
	case "emails.receiving":
		switch tc.Method {
		case "get":
			_, err := c.Emails.Receiving.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Emails.Receiving.List(ctx, argListOpts(args, 0)...)
			return err
		}
	case "emails.receiving.attachments":
		switch tc.Method {
		case "get":
			_, err := c.Emails.Receiving.Attachments.Get(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "list":
			_, err := c.Emails.Receiving.Attachments.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		}
	case "batch":
		rawList, _ := args[0].([]any)
		reqs := make([]resend.SendEmailRequest, 0, len(rawList))
		for _, item := range rawList {
			if m, ok := item.(map[string]any); ok {
				reqs = append(reqs, toSendEmailRequest(m))
			}
		}
		switch tc.Method {
		case "send":
			_, err := c.Batch.Send(ctx, reqs, argBatchOpts(args, 1)...)
			return err
		case "create":
			_, err := c.Batch.Create(ctx, reqs, argBatchOpts(args, 1)...)
			return err
		}
	case "domains":
		switch tc.Method {
		case "create":
			_, err := c.Domains.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Domains.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Domains.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Domains.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Domains.Remove(ctx, argStr(args, 0))
			return err
		case "verify":
			if len(args) > 1 {
				_, err := c.Domains.Verify(ctx, argStr(args, 0), argRes(args, 1))
				return err
			}
			_, err := c.Domains.Verify(ctx, argStr(args, 0))
			return err
		}
	case "domains.claims":
		switch tc.Method {
		case "create":
			_, err := c.Domains.Claims.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Domains.Claims.Get(ctx, argStr(args, 0))
			return err
		case "verify":
			_, err := c.Domains.Claims.Verify(ctx, argStr(args, 0))
			return err
		}
	case "domains.forge":
		if tc.Method == "enable" {
			if len(args) > 1 {
				_, err := c.Domains.Forge.Enable(ctx, argStr(args, 0), argRes(args, 1))
				return err
			}
			_, err := c.Domains.Forge.Enable(ctx, argStr(args, 0))
			return err
		}
	case "apiKeys":
		switch tc.Method {
		case "create":
			_, err := c.APIKeys.Create(ctx, argRes(args, 0))
			return err
		case "list":
			_, err := c.APIKeys.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.APIKeys.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.APIKeys.Remove(ctx, argStr(args, 0))
			return err
		}
	case "audiences":
		switch tc.Method {
		case "create":
			_, err := c.Audiences.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Audiences.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Audiences.List(ctx, argListOpts(args, 0)...)
			return err
		case "remove":
			_, err := c.Audiences.Remove(ctx, argStr(args, 0))
			return err
		}
	case "contacts":
		switch tc.Method {
		case "create":
			_, err := c.Contacts.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Contacts.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Contacts.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Contacts.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Contacts.Remove(ctx, argStr(args, 0))
			return err
		}
	case "contacts.imports":
		switch tc.Method {
		case "create":
			params := argRes(args, 0)
			if fc, ok := params["file_contents"].(string); ok {
				delete(params, "file_contents")
				params["file"] = resend.UploadFile{
					Filename: "file",
					Reader:   strings.NewReader(fc),
				}
			}
			_, err := c.Contacts.Imports.Create(ctx, params)
			return err
		case "get":
			_, err := c.Contacts.Imports.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Contacts.Imports.List(ctx, argListOpts(args, 0)...)
			return err
		}
	case "contacts.segments":
		switch tc.Method {
		case "add":
			_, err := c.Contacts.Segments.Add(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "list":
			_, err := c.Contacts.Segments.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "remove":
			_, err := c.Contacts.Segments.Remove(ctx, argStr(args, 0), argStr(args, 1))
			return err
		}
	case "contacts.topics":
		switch tc.Method {
		case "list":
			_, err := c.Contacts.Topics.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "get":
			_, err := c.Contacts.Topics.Get(ctx, argStr(args, 0))
			return err
		case "update":
			rawTopics, _ := args[1].([]any)
			topics := make([]resend.Resource, 0, len(rawTopics))
			for _, item := range rawTopics {
				if m, ok := item.(map[string]any); ok {
					topics = append(topics, resend.Resource(m))
				}
			}
			_, err := c.Contacts.Topics.Update(ctx, argStr(args, 0), topics)
			return err
		}
	case "contactProperties":
		switch tc.Method {
		case "create":
			_, err := c.ContactProperties.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.ContactProperties.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.ContactProperties.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.ContactProperties.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.ContactProperties.Remove(ctx, argStr(args, 0))
			return err
		}
	case "segments":
		switch tc.Method {
		case "create":
			_, err := c.Segments.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Segments.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Segments.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Segments.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Segments.Remove(ctx, argStr(args, 0))
			return err
		}
	case "topics":
		switch tc.Method {
		case "create":
			_, err := c.Topics.Create(ctx, argRes(args, 0), argReqOpts(args, 1)...)
			return err
		case "get":
			_, err := c.Topics.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Topics.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Topics.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Topics.Remove(ctx, argStr(args, 0))
			return err
		}
	case "broadcasts":
		switch tc.Method {
		case "create":
			_, err := c.Broadcasts.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Broadcasts.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Broadcasts.List(ctx, argListOpts(args, 0)...)
			return err
		case "recipients":
			_, err := c.Broadcasts.Recipients(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "update":
			_, err := c.Broadcasts.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "send":
			_, err := c.Broadcasts.Send(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "cancel":
			_, err := c.Broadcasts.Cancel(ctx, argStr(args, 0))
			return err
		case "duplicate":
			_, err := c.Broadcasts.Duplicate(ctx, argStr(args, 0))
			return err
		case "remove":
			_, err := c.Broadcasts.Remove(ctx, argStr(args, 0))
			return err
		}
	case "broadcasts.clickedLinks":
		if tc.Method == "list" {
			_, err := c.Broadcasts.ClickedLinks.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		}
	case "templates":
		switch tc.Method {
		case "create":
			_, err := c.Templates.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Templates.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Templates.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Templates.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Templates.Remove(ctx, argStr(args, 0))
			return err
		case "publish":
			_, err := c.Templates.Publish(ctx, argStr(args, 0))
			return err
		case "duplicate":
			_, err := c.Templates.Duplicate(ctx, argStr(args, 0))
			return err
		}
	case "webhooks":
		switch tc.Method {
		case "create":
			_, err := c.Webhooks.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Webhooks.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Webhooks.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Webhooks.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Webhooks.Remove(ctx, argStr(args, 0))
			return err
		case "rotateSigningSecret":
			_, err := c.Webhooks.RotateSigningSecret(ctx, argStr(args, 0))
			return err
		}
	case "webhooks.events":
		switch tc.Method {
		case "list":
			_, err := c.Webhooks.Events.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "get":
			_, err := c.Webhooks.Events.Get(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "replay":
			_, err := c.Webhooks.Events.Replay(ctx, argStr(args, 0), argStr(args, 1))
			return err
		}
	case "webhooks.events.attempts":
		if tc.Method == "list" {
			_, err := c.Webhooks.Events.Attempts.List(ctx, argStr(args, 0), argStr(args, 1), argListOpts(args, 2)...)
			return err
		}
	case "automations":
		switch tc.Method {
		case "create":
			_, err := c.Automations.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Automations.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Automations.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Automations.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Automations.Remove(ctx, argStr(args, 0))
			return err
		case "duplicate":
			_, err := c.Automations.Duplicate(ctx, argStr(args, 0))
			return err
		case "stop":
			_, err := c.Automations.Stop(ctx, argStr(args, 0))
			return err
		}
	case "automations.runs":
		switch tc.Method {
		case "get":
			_, err := c.Automations.Runs.Get(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "list":
			_, err := c.Automations.Runs.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		}
	case "events":
		switch tc.Method {
		case "create":
			_, err := c.Events.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Events.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Events.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Events.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Events.Remove(ctx, argStr(args, 0))
			return err
		case "send":
			_, err := c.Events.Send(ctx, argRes(args, 0), argReqOpts(args, 1)...)
			return err
		}
	case "inboxes":
		switch tc.Method {
		case "create":
			_, err := c.Inboxes.Create(ctx, argRes(args, 0))
			return err
		case "get":
			_, err := c.Inboxes.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Inboxes.List(ctx, argListOpts(args, 0)...)
			return err
		case "update":
			_, err := c.Inboxes.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "remove":
			_, err := c.Inboxes.Remove(ctx, argStr(args, 0))
			return err
		}
	case "inboxes.agent":
		switch tc.Method {
		case "get":
			_, err := c.Inboxes.Agent.Get(ctx, argStr(args, 0))
			return err
		case "update":
			_, err := c.Inboxes.Agent.Update(ctx, argStr(args, 0), argRes(args, 1))
			return err
		}
	case "inboxes.drafts":
		switch tc.Method {
		case "list":
			_, err := c.Inboxes.Drafts.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "create":
			_, err := c.Inboxes.Drafts.Create(ctx, argStr(args, 0), argRes(args, 1), argReqOpts(args, 2)...)
			return err
		case "get":
			_, err := c.Inboxes.Drafts.Get(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "update":
			_, err := c.Inboxes.Drafts.Update(ctx, argStr(args, 0), argStr(args, 1), argRes(args, 2))
			return err
		case "remove":
			_, err := c.Inboxes.Drafts.Remove(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "send":
			_, err := c.Inboxes.Drafts.Send(ctx, argStr(args, 0), argStr(args, 1), argRes(args, 2), argReqOpts(args, 3)...)
			return err
		}
	case "inboxes.labels":
		switch tc.Method {
		case "list":
			_, err := c.Inboxes.Labels.List(ctx, argStr(args, 0))
			return err
		case "create":
			_, err := c.Inboxes.Labels.Create(ctx, argStr(args, 0), argRes(args, 1))
			return err
		case "update":
			_, err := c.Inboxes.Labels.Update(ctx, argStr(args, 0), argStr(args, 1), argRes(args, 2))
			return err
		case "remove":
			_, err := c.Inboxes.Labels.Remove(ctx, argStr(args, 0), argStr(args, 1))
			return err
		}
	case "inboxes.threads":
		switch tc.Method {
		case "list":
			_, err := c.Inboxes.Threads.List(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "search":
			_, err := c.Inboxes.Threads.Search(ctx, argStr(args, 0), argListOpts(args, 1)...)
			return err
		case "get":
			_, err := c.Inboxes.Threads.Get(ctx, argStr(args, 0), argStr(args, 1))
			return err
		case "update":
			_, err := c.Inboxes.Threads.Update(ctx, argStr(args, 0), argStr(args, 1), argRes(args, 2))
			return err
		case "remove":
			_, err := c.Inboxes.Threads.Remove(ctx, argStr(args, 0), argStr(args, 1))
			return err
		}
	case "inboxes.threads.emails":
		switch tc.Method {
		case "list":
			_, err := c.Inboxes.Threads.Emails.List(ctx, argStr(args, 0), argStr(args, 1), argListOpts(args, 2)...)
			return err
		case "get":
			_, err := c.Inboxes.Threads.Emails.Get(ctx, argStr(args, 0), argStr(args, 1), argStr(args, 2))
			return err
		case "reply":
			_, err := c.Inboxes.Threads.Emails.Reply(ctx, argStr(args, 0), argStr(args, 1), argStr(args, 2), argRes(args, 3), argReqOpts(args, 4)...)
			return err
		case "forward":
			_, err := c.Inboxes.Threads.Emails.Forward(ctx, argStr(args, 0), argStr(args, 1), argStr(args, 2), argRes(args, 3), argReqOpts(args, 4)...)
			return err
		}
	case "inboxes.threads.labels":
		switch tc.Method {
		case "add":
			_, err := c.Inboxes.Threads.Labels.Add(ctx, argStr(args, 0), argStr(args, 1), argRes(args, 2))
			return err
		case "set":
			_, err := c.Inboxes.Threads.Labels.Set(ctx, argStr(args, 0), argStr(args, 1), argRes(args, 2))
			return err
		case "remove":
			_, err := c.Inboxes.Threads.Labels.Remove(ctx, argStr(args, 0), argStr(args, 1), argStr(args, 2))
			return err
		}
	case "logs":
		switch tc.Method {
		case "get":
			_, err := c.Logs.Get(ctx, argStr(args, 0))
			return err
		case "list":
			_, err := c.Logs.List(ctx, argListOpts(args, 0)...)
			return err
		}
	case "suppressions":
		switch tc.Method {
		case "get":
			_, err := c.Suppressions.Get(ctx, argStr(args, 0))
			return err
		case "add":
			_, err := c.Suppressions.Add(ctx, argRes(args, 0))
			return err
		case "list":
			_, err := c.Suppressions.List(ctx, argListOpts(args, 0)...)
			return err
		case "remove":
			_, err := c.Suppressions.Remove(ctx, argStr(args, 0))
			return err
		}
	case "suppressions.batch":
		switch tc.Method {
		case "add":
			_, err := c.Suppressions.Batch.Add(ctx, argRes(args, 0))
			return err
		case "remove":
			_, err := c.Suppressions.Batch.Remove(ctx, argRes(args, 0))
			return err
		}
	case "usage":
		if tc.Method == "get" {
			_, err := c.Usage.Get(ctx)
			return err
		}
	}
	return errors.New("unhandled conformance service/method: " + tc.Service + "." + tc.Method)
}
