// Source: resend/resend-php v1.20.0, Payload::upload (MIT).

package resend

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"reflect"
	"slices"
)

// UploadFile provides a filename and content reader for a multipart field.
// PHP equivalent: a file resource passed to Resend\ValueObjects\Transporter\Payload::upload.
type UploadFile struct {
	// Filename is the multipart filename, for example "contacts.csv".
	Filename string
	// Reader supplies file content. The caller retains ownership of the reader.
	Reader io.Reader
}

type multipartPayload Resource

func (p multipartPayload) write(buffer *bytes.Buffer, budget int64, key string) (string, error) {
	limited := limitedBuffer{buffer: buffer, remaining: budget}
	writer := multipart.NewWriter(&limited)
	for _, name := range slices.Sorted(maps.Keys(p)) {
		if name == "" || hasHeaderControls(name) {
			return "", ErrHeaderInjection
		}
		if int64(len(name)) > limited.remaining {
			return "", ErrAttachmentTooLarge
		}
		value := p[name]
		switch value := value.(type) {
		case UploadFile:
			if err := writeUpload(writer, name, value, &limited, key); err != nil {
				return "", err
			}
		case io.Reader:
			if err := writeUpload(writer, name, UploadFile{Filename: name, Reader: value}, &limited, key); err != nil {
				return "", err
			}
		default:
			field, err := multipartField(value, limited.remaining)
			if err != nil {
				if errors.Is(err, ErrAttachmentTooLarge) {
					return "", ErrAttachmentTooLarge
				}
				return "", fmt.Errorf("%w: cannot encode multipart field: %s", ErrInvalidArgument, scrub(err.Error(), key))
			}
			if int64(len(field)) > limited.remaining {
				return "", ErrAttachmentTooLarge
			}
			if err := writer.WriteField(name, field); err != nil {
				return "", err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return writer.FormDataContentType(), nil
}

func multipartField(value any, remaining int64) (string, error) {
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		// Bound structured field size before json.Marshal allocates its output.
		limit := remaining
		if err := consumeMultipartJSON(&limit, rv, 0); err != nil {
			return "", err
		}
		var buf bytes.Buffer
		lb := limitedBuffer{buffer: &buf, remaining: remaining}
		enc := json.NewEncoder(&lb)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(value); err != nil {
			return "", err
		}
		return string(bytes.TrimSuffix(buf.Bytes(), []byte("\n"))), nil
	default:
		if s, ok := value.(string); ok {
			if int64(len(s)) > remaining {
				return "", ErrAttachmentTooLarge
			}
			return s, nil
		}
		return phpScalar(value), nil
	}
}

func consumeMultipartJSON(budget *int64, value reflect.Value, depth int) error {
	if depth > 64 {
		return ErrInvalidArgument
	}
	for value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		if value.IsNil() {
			if !consumeBytes(budget, 4) {
				return ErrAttachmentTooLarge
			}
			return nil
		}
		value = value.Elem()
	}
	if value.Kind() == reflect.Struct {
		if !consumeBytes(budget, 2) {
			return ErrAttachmentTooLarge
		}
		t := value.Type()
		for i := 0; i < value.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			if !consumeBytes(budget, int64(len(f.Name))+4) {
				return ErrAttachmentTooLarge
			}
			if err := consumeMultipartJSON(budget, value.Field(i), depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return consumeJSONValue(budget, value, depth)
}

type limitedBuffer struct {
	buffer    *bytes.Buffer
	remaining int64
}

func (b *limitedBuffer) Write(data []byte) (int, error) {
	if !consumeBytes(&b.remaining, int64(len(data))) {
		return 0, ErrAttachmentTooLarge
	}
	return b.buffer.Write(data)
}

func writeUpload(writer *multipart.Writer, name string, file UploadFile, buffer *limitedBuffer, key string) error {
	if int64(len(file.Filename)) > buffer.remaining {
		return ErrAttachmentTooLarge
	}
	if !validFilename(file.Filename) || file.Reader == nil {
		return ErrInvalidAttachment
	}
	part, err := writer.CreateFormFile(name, file.Filename)
	if err != nil {
		return err
	}
	// Bound reads as well as writes, including for readers implementing io.WriterTo.
	if _, err := io.Copy(part, io.LimitReader(file.Reader, buffer.remaining)); err != nil {
		if errors.Is(err, ErrAttachmentTooLarge) {
			return ErrAttachmentTooLarge
		}
		return fmt.Errorf("%w: cannot read multipart file: %s", ErrInvalidAttachment, scrub(err.Error(), key))
	}
	if buffer.remaining == 0 {
		// The closing boundary alone would exceed the budget.
		return ErrAttachmentTooLarge
	}
	return nil
}
