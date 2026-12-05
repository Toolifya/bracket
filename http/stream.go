package http

import (
	"errors"
	"io"
)

// FileStream describes a file written by FormFileStream.
type FileStream struct {
	// Field is the multipart form field name.
	Field string
	// Filename is the sanitized client-provided file name.
	Filename string
	// ContentType is the declared part type, or application/octet-stream.
	ContentType string
	// Size is the number of bytes written to the destination.
	Size int64
}

// FormFileStream streams the first file part named field into dst without
// buffering the whole request body. maxBytes bounds the written file; a
// non-positive value uses DefaultMaxFormBodyBytes. It returns ErrFileNotFound
// when no file part matches and ErrBodyTooLarge when the file exceeds maxBytes.
//
// FormFileStream and ParseMultipartForm/FormFile must not be mixed for the same
// request; if the form was already parsed, FormFileStream streams from the
// parsed file header instead.
func (c *Context) FormFileStream(field string, maxBytes int64, dst io.Writer) (FileStream, error) {
	if c == nil {
		return FileStream{}, ErrNilContext
	}
	if c.Request == nil {
		return FileStream{}, ErrNilRequest
	}
	if dst == nil {
		return FileStream{}, ErrNilWriter
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxFormBodyBytes
	}

	if c.Request.MultipartForm != nil {
		return c.formFileStreamParsed(field, maxBytes, dst)
	}

	reader, err := c.Request.MultipartReader()
	if err != nil {
		return FileStream{}, NewError(StatusUnsupportedMediaType, "unsupported form content type").With(ErrUnsupportedFormContentType)
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return FileStream{}, ErrFileNotFound
		}
		if err != nil {
			if errors.Is(err, ErrBodyTooLarge) {
				return FileStream{}, ErrBodyTooLarge
			}
			return FileStream{}, BadRequest("request body must be a valid multipart form").With(err)
		}
		if part.FormName() != field || part.FileName() == "" {
			_ = part.Close()
			continue
		}

		info := FileStream{
			Field:       field,
			Filename:    safeFilename(part.FileName()),
			ContentType: part.Header.Get("Content-Type"),
		}
		if info.ContentType == "" {
			info.ContentType = "application/octet-stream"
		}
		n, copyErr := io.Copy(&limitWriter{writer: dst, remaining: maxBytes}, part)
		closeErr := part.Close()
		if copyErr != nil {
			if errors.Is(copyErr, ErrBodyTooLarge) {
				return FileStream{}, ErrBodyTooLarge
			}
			return FileStream{}, copyErr
		}
		if closeErr != nil {
			return FileStream{}, closeErr
		}
		info.Size = n
		return info, nil
	}
}

func (c *Context) formFileStreamParsed(field string, maxBytes int64, dst io.Writer) (FileStream, error) {
	file, err := c.FormFile(field)
	if err != nil {
		return FileStream{}, err
	}
	if file.Size > maxBytes {
		return FileStream{}, ErrBodyTooLarge
	}
	source, err := file.Open()
	if err != nil {
		return FileStream{}, err
	}
	defer source.Close()

	n, err := io.Copy(&limitWriter{writer: dst, remaining: maxBytes}, source)
	if err != nil {
		if errors.Is(err, ErrBodyTooLarge) {
			return FileStream{}, ErrBodyTooLarge
		}
		return FileStream{}, err
	}
	return FileStream{
		Field:       field,
		Filename:    file.Filename,
		ContentType: file.ContentType,
		Size:        n,
	}, nil
}

// limitWriter writes at most remaining bytes and reports ErrBodyTooLarge when
// more data arrives, so streaming uploads never write past their limit.
type limitWriter struct {
	writer    io.Writer
	remaining int64
}

func (w *limitWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.remaining {
		if w.remaining > 0 {
			if _, err := w.writer.Write(p[:w.remaining]); err != nil {
				return 0, err
			}
			w.remaining = 0
		}
		return 0, ErrBodyTooLarge
	}
	n, err := w.writer.Write(p)
	w.remaining -= int64(n)
	return n, err
}
