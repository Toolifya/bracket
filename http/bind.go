package http

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	stdhttp "net/http"
	"net/url"
)

// DefaultMaxFormBodyBytes is the default application/x-www-form-urlencoded
// request body limit (10 MiB).
const DefaultMaxFormBodyBytes int64 = 10 << 20

const (
	formContentType          = "application/x-www-form-urlencoded"
	multipartFormContentType = "multipart/form-data"
)

// Validator is implemented by request types with a generated Validate method.
type Validator interface {
	Validate() error
}

// FormBinder is implemented by request types with generated form binding.
// Generated code reads the fields declared with form tags.
type FormBinder interface {
	BindForm(form url.Values) error
}

// BindJSON strictly decodes the request body into target and then runs
// target.Validate when target implements Validator. Decode failures become
// 400 responses; validation failures are handled as 422 responses by the
// default error handler.
func (c *Context) BindJSON(target any) error {
	if err := c.DecodeJSON(target); err != nil {
		if errors.Is(err, ErrBodyTooLarge) || errors.Is(err, ErrNilContext) || errors.Is(err, ErrNilRequest) || errors.Is(err, ErrNilBody) {
			return err
		}
		return BadRequest("request body must be valid JSON").With(err)
	}
	if validator, ok := target.(Validator); ok {
		return validator.Validate()
	}
	return nil
}

// BindForm parses the request body and query string into target, then runs
// target.Validate when target implements Validator. Body values take
// precedence over query values. Types opt in with form struct tags so that
// bracket generate emits a BindForm method.
//
// Both application/x-www-form-urlencoded and multipart/form-data bodies are
// accepted. Multipart text fields bind like URL-encoded values; uploaded files
// are read separately through FormFile and FormFiles.
//
// The body is limited by DefaultMaxFormBodyBytes.
func (c *Context) BindForm(target any) error {
	return c.BindFormLimit(target, DefaultMaxFormBodyBytes)
}

// BindFormLimit is BindForm with an explicit request body limit. Non-positive
// limits fall back to DefaultMaxFormBodyBytes. Aşım ErrBodyTooLarge üretir ve
// AsError bunu 413'e çevirir.
func (c *Context) BindFormLimit(target any, limit int64) error {
	if c == nil {
		return ErrNilContext
	}
	if c.Request == nil {
		return ErrNilRequest
	}
	if limit <= 0 {
		limit = DefaultMaxFormBodyBytes
	}

	binder, ok := target.(FormBinder)
	if !ok {
		return Internal("form binding is not generated for the request type").With(ErrNoFormBinder)
	}

	values, err := c.formValues(limit)
	if err != nil {
		return err
	}
	if err := binder.BindForm(values); err != nil {
		return err
	}
	if validator, ok := target.(Validator); ok {
		return validator.Validate()
	}
	return nil
}

func (c *Context) formValues(limit int64) (url.Values, error) {
	if c.Request.URL == nil {
		return nil, BadRequest("request URL is missing")
	}

	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		return nil, BadRequest("query string must be valid").With(err)
	}

	var body url.Values
	if requestHasBody(c.Request) {
		mediaType, _, err := mime.ParseMediaType(c.Request.Header.Get("Content-Type"))
		if err != nil {
			return nil, NewError(StatusUnsupportedMediaType, "unsupported form content type").With(ErrUnsupportedFormContentType)
		}
		switch mediaType {
		case formContentType:
			if c.Request.PostForm != nil {
				body = c.Request.PostForm
			} else {
				if c.Request.Body == nil {
					return nil, ErrNilBody
				}
				if c.Request.ContentLength > limit {
					return nil, ErrBodyTooLarge
				}
				data, err := io.ReadAll(&boundedReader{reader: c.Request.Body, remaining: limit})
				if err != nil {
					if errors.Is(err, ErrBodyTooLarge) {
						return nil, ErrBodyTooLarge
					}
					return nil, BadRequest("request body must be a valid form").With(err)
				}
				body, err = url.ParseQuery(string(data))
				if err != nil {
					return nil, BadRequest("request body must be a valid form").With(err)
				}
			}
		case multipartFormContentType:
			if err := parseMultipartForm(c, limit); err != nil {
				return nil, err
			}
			body = c.Request.MultipartForm.Value
		default:
			return nil, NewError(StatusUnsupportedMediaType, "unsupported form content type").With(ErrUnsupportedFormContentType)
		}
	} else if c.Request.PostForm != nil {
		body = c.Request.PostForm
	}

	values := make(url.Values, len(body)+len(query))
	for key, list := range body {
		values[key] = append(values[key], list...)
	}
	for key, list := range query {
		values[key] = append(values[key], list...)
	}
	return values, nil
}

// parseMultipartForm reads a bounded multipart/form-data body into
// c.Request.MultipartForm. The whole body is bounded before parsing, so file
// parts never spill to temporary files.
func parseMultipartForm(c *Context, limit int64) error {
	if c.Request.MultipartForm != nil {
		return nil
	}
	mediaType, params, err := mime.ParseMediaType(c.Request.Header.Get("Content-Type"))
	if err != nil || mediaType != multipartFormContentType || params["boundary"] == "" {
		return NewError(StatusUnsupportedMediaType, "unsupported form content type").With(ErrUnsupportedFormContentType)
	}
	if c.Request.Body == nil || c.Request.Body == stdhttp.NoBody {
		return ErrNilBody
	}
	if c.Request.ContentLength > limit {
		return ErrBodyTooLarge
	}
	data, err := io.ReadAll(&boundedReader{reader: c.Request.Body, remaining: limit})
	if err != nil {
		if errors.Is(err, ErrBodyTooLarge) {
			return ErrBodyTooLarge
		}
		return BadRequest("request body must be a valid multipart form").With(err)
	}
	reader := multipart.NewReader(bytes.NewReader(data), params["boundary"])
	form, err := reader.ReadForm(limit)
	if err != nil {
		if errors.Is(err, multipart.ErrMessageTooLarge) {
			return ErrBodyTooLarge
		}
		return BadRequest("request body must be a valid multipart form").With(err)
	}
	c.Request.MultipartForm = form
	return nil
}

// requestHasBody reports whether the request may carry a body. An explicit
// zero ContentLength without chunked transfer encoding is treated as empty.
func requestHasBody(r *stdhttp.Request) bool {
	if r.Body == nil || r.Body == stdhttp.NoBody {
		return false
	}
	if r.ContentLength != 0 {
		return true
	}
	return len(r.TransferEncoding) > 0
}
