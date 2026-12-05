package http

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	stdhttp "net/http"
	"os"
	"path/filepath"
	"strings"
)

// ErrFileNotFound is returned when a form field has no uploaded file.
var ErrFileNotFound = errors.New("http: uploaded file not found")

// DefaultMaxFileBytes bounds File.Bytes and File.DetectContentType reads
// (10 MiB).
const DefaultMaxFileBytes int64 = 10 << 20

// File is one uploaded multipart file. It keeps the original header so the
// contents can be streamed, read into memory or saved to disk.
type File struct {
	// Name is the form field name the file was sent under.
	Name string
	// Filename is the client-provided file name with any directory part and
	// control characters removed.
	Filename string
	// ContentType is the declared part type, or application/octet-stream.
	ContentType string
	// Size is the number of bytes in the uploaded file.
	Size int64

	header *multipart.FileHeader
}

func newFile(name string, header *multipart.FileHeader) *File {
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return &File{
		Name:        name,
		Filename:    safeFilename(header.Filename),
		ContentType: contentType,
		Size:        header.Size,
		header:      header,
	}
}

// Open opens the uploaded file for reading. The caller must close it.
func (f *File) Open() (multipart.File, error) {
	if f == nil || f.header == nil {
		return nil, ErrFileNotFound
	}
	return f.header.Open()
}

// Bytes reads at most limit bytes from the file. A non-positive limit uses
// DefaultMaxFileBytes.
func (f *File) Bytes(limit int64) ([]byte, error) {
	if f == nil || f.header == nil {
		return nil, ErrFileNotFound
	}
	if limit <= 0 {
		limit = DefaultMaxFileBytes
	}
	source, err := f.header.Open()
	if err != nil {
		return nil, err
	}
	defer source.Close()
	return io.ReadAll(io.LimitReader(source, limit))
}

// DetectContentType returns the declared type, or sniffs the first 512 bytes
// when the declared type is generic. HTML is never reported as text/html: a
// declared text/html type and HTML content both become
// application/octet-stream. SVG is active content, so serve uploads with
// Content-Disposition: attachment and X-Content-Type-Options: nosniff.
func (f *File) DetectContentType() (string, error) {
	if f == nil || f.header == nil {
		return "", ErrFileNotFound
	}
	data, err := f.Bytes(512)
	if err != nil {
		return "", err
	}
	declared := strings.ToLower(strings.TrimSpace(f.ContentType))
	if strings.HasPrefix(declared, "text/html") {
		return "application/octet-stream", nil
	}
	if len(data) == 0 {
		if f.ContentType != "" && f.ContentType != "application/octet-stream" {
			return f.ContentType, nil
		}
		return "application/octet-stream", nil
	}
	detected := stdhttp.DetectContentType(data)
	if strings.HasPrefix(detected, "text/html") {
		return "application/octet-stream", nil
	}
	if f.ContentType != "" && f.ContentType != "application/octet-stream" {
		return f.ContentType, nil
	}
	return detected, nil
}

// Save writes the file into dir under its sanitized Filename and returns the
// full path. dir is created when missing. Save refuses to overwrite an existing
// file so a client cannot clobber another upload by reusing a name; use Open
// when a different storage strategy is needed.
func (f *File) Save(dir string) (string, error) {
	if f == nil || f.header == nil {
		return "", ErrFileNotFound
	}
	if dir == "" {
		return "", errors.New("http: file save directory is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, f.Filename)
	target, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	source, err := f.header.Open()
	if err != nil {
		target.Close()
		return "", err
	}
	defer source.Close()
	if _, err := io.Copy(target, source); err != nil {
		target.Close()
		return "", err
	}
	if err := target.Close(); err != nil {
		return "", err
	}
	return path, nil
}

// safeFilename strips directory parts and control characters so an uploaded
// name can never escape the target directory.
func safeFilename(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if r == 0 || r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "upload"
	}
	return name
}

// MultipartForm parses and caches the multipart form with the default body
// limit. Text values are also bound by BindForm; uploaded files are read
// through FormFile and FormFiles.
func (c *Context) MultipartForm() (*multipart.Form, error) {
	return c.ParseMultipartForm(DefaultMaxFormBodyBytes)
}

// ParseMultipartForm parses a multipart/form-data body with an explicit limit.
// A non-positive limit uses DefaultMaxFormBodyBytes. The parsed form is cached
// on the request, so repeated calls and BindForm share one parse.
func (c *Context) ParseMultipartForm(limit int64) (*multipart.Form, error) {
	if c == nil {
		return nil, ErrNilContext
	}
	if c.Request == nil {
		return nil, ErrNilRequest
	}
	if c.Request.MultipartForm != nil {
		return c.Request.MultipartForm, nil
	}
	if limit <= 0 {
		limit = DefaultMaxFormBodyBytes
	}
	if err := parseMultipartForm(c, limit); err != nil {
		return nil, err
	}
	return c.Request.MultipartForm, nil
}

// FormFile returns the first uploaded file sent under name. It returns
// ErrFileNotFound when the field is absent.
func (c *Context) FormFile(name string) (*File, error) {
	files, err := c.FormFiles(name)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, ErrFileNotFound
	}
	return files[0], nil
}

// FormFiles returns every uploaded file sent under name. The result is nil
// when the field is absent or the request is not multipart.
func (c *Context) FormFiles(name string) ([]*File, error) {
	if c == nil {
		return nil, ErrNilContext
	}
	if c.Request == nil {
		return nil, ErrNilRequest
	}
	if c.Request.MultipartForm == nil {
		if !requestHasBody(c.Request) || !isMultipartRequest(c.Request) {
			return nil, nil
		}
	}
	form, err := c.MultipartForm()
	if err != nil {
		return nil, err
	}
	if form == nil {
		return nil, nil
	}
	headers := form.File[name]
	if len(headers) == 0 {
		return nil, nil
	}
	files := make([]*File, 0, len(headers))
	for _, header := range headers {
		files = append(files, newFile(name, header))
	}
	return files, nil
}

func isMultipartRequest(r *stdhttp.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mediaType == multipartFormContentType
}
