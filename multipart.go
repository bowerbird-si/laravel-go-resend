// Source: resend/resend-php v1.20.0, Payload::upload (MIT).

package resend

import (
	"bytes"
	"encoding/json"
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
	writer := multipart.NewWriter(buffer)
	for _, name := range slices.Sorted(maps.Keys(p)) {
		if name == "" || hasHeaderControls(name) {
			return "", ErrHeaderInjection
		}
		value := p[name]
		switch value := value.(type) {
		case UploadFile:
			if err := writeUpload(writer, name, value, &budget, key); err != nil {
				return "", err
			}
		case io.Reader:
			if err := writeUpload(writer, name, UploadFile{Filename: name, Reader: value}, &budget, key); err != nil {
				return "", err
			}
		default:
			field, err := multipartField(value)
			if err != nil {
				return "", fmt.Errorf("%w: cannot encode multipart field: %s", ErrInvalidArgument, scrub(err.Error(), key))
			}
			if int64(len(field)) > budget {
				return "", ErrAttachmentTooLarge
			}
			budget -= int64(len(field))
			if err := writer.WriteField(name, field); err != nil {
				return "", fmt.Errorf("%w: cannot write multipart field: %s", ErrInvalidArgument, scrub(err.Error(), key))
			}
		}
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("%w: cannot close multipart body: %s", ErrInvalidArgument, scrub(err.Error(), key))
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

func writeUpload(writer *multipart.Writer, name string, file UploadFile, budget *int64, key string) error {
	if !validFilename(file.Filename) || file.Reader == nil {
		return ErrInvalidAttachment
	}
	part, err := writer.CreateFormFile(name, file.Filename)
	if err != nil {
		return fmt.Errorf("%w: cannot create multipart file: %s", ErrInvalidAttachment, scrub(err.Error(), key))
	}
	size, err := io.Copy(part, io.LimitReader(file.Reader, *budget))
	if err != nil {
		return fmt.Errorf("%w: cannot read multipart file: %s", ErrInvalidAttachment, scrub(err.Error(), key))
	}
	*budget -= size
	if *budget == 0 {
		var overflow [1]byte
		n, err := io.ReadFull(file.Reader, overflow[:])
		if n != 0 {
			return ErrAttachmentTooLarge
		}
		if err != io.EOF {
			return fmt.Errorf("%w: cannot read multipart file: %s", ErrInvalidAttachment, scrub(err.Error(), key))
		}
	}
	return nil
}
