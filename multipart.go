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
			field, err := multipartField(value)
			if err != nil {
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

func multipartField(value any) (string, error) {
	switch reflect.ValueOf(value).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array, reflect.Struct:
		body, err := json.Marshal(value)
		return string(body), err
	default:
		return phpScalar(value), nil
	}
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
