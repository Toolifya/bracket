package http

import (
	"errors"
	"io"
	"mime/multipart"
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

// FormFilesStream streams every file part named field without buffering the
// whole request body. For each file it calls create with the sanitized
// metadata and writes the file bytes into the returned writer. maxBytes bounds
// each file; a non-positive value uses DefaultMaxFormBodyBytes. When a file
// exceeds maxBytes, its destination may contain the bytes written before the
// limit was reached.
//
// If a writer implements io.Closer, FormFilesStream closes it after the file is
// written or when streaming that file fails. Processing stops at the first
// error; files streamed before it are returned with the error.
//
// It follows FormFiles semantics: an absent field or a non-multipart request
// yields no files and no error. FormFilesStream must not be mixed with
// ParseMultipartForm/FormFile on the same request; if the form was already
// parsed, it streams from the parsed file headers instead.
func (c *Context) FormFilesStream(field string, maxBytes int64, create func(FileStream) (io.Writer, error)) ([]FileStream, error) {
	if c == nil {
		return nil, ErrNilContext
	}
	if c.Request == nil {
		return nil, ErrNilRequest
	}
	if create == nil {
		return nil, ErrNilWriter
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxFormBodyBytes
	}

	if c.Request.MultipartForm != nil {
		return c.formFilesStreamParsed(field, maxBytes, create)
	}
	if !requestHasBody(c.Request) || !isMultipartRequest(c.Request) {
		return nil, nil
	}

	reader, err := c.Request.MultipartReader()
	if err != nil {
		return nil, NewError(StatusUnsupportedMediaType, "unsupported form content type").With(ErrUnsupportedFormContentType)
	}
	var files []FileStream
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			return files, nil
		}
		if err != nil {
			return files, BadRequest("request body must be a valid multipart form").With(err)
		}
		if part.FormName() != field || part.FileName() == "" {
			_ = part.Close()
			continue
		}
		info, err := streamPart(part, field, maxBytes, create)
		if err != nil {
			return files, err
		}
		files = append(files, info)
	}
}

// streamPart writes one matching file part into the writer returned by create.
func streamPart(part *multipart.Part, field string, maxBytes int64, create func(FileStream) (io.Writer, error)) (FileStream, error) {
	info := FileStream{
		Field:       field,
		Filename:    safeFilename(part.FileName()),
		ContentType: part.Header.Get("Content-Type"),
	}
	if info.ContentType == "" {
		info.ContentType = "application/octet-stream"
	}
	dst, err := create(info)
	if err != nil {
		_ = part.Close()
		return FileStream{}, err
	}
	if dst == nil {
		_ = part.Close()
		return FileStream{}, ErrNilWriter
	}

	n, copyErr := io.Copy(&limitWriter{writer: dst, remaining: maxBytes}, part)
	partErr := part.Close()
	dstErr := closeIfCloser(dst)
	if copyErr != nil {
		if errors.Is(copyErr, ErrBodyTooLarge) {
			return FileStream{}, ErrBodyTooLarge
		}
		return FileStream{}, copyErr
	}
	if partErr != nil {
		return FileStream{}, partErr
	}
	if dstErr != nil {
		return FileStream{}, dstErr
	}
	info.Size = n
	return info, nil
}

func (c *Context) formFilesStreamParsed(field string, maxBytes int64, create func(FileStream) (io.Writer, error)) ([]FileStream, error) {
	files, err := c.FormFiles(field)
	if err != nil {
		return nil, err
	}
	var out []FileStream
	for _, file := range files {
		if file.Size > maxBytes {
			return out, ErrBodyTooLarge
		}
		info := FileStream{
			Field:       field,
			Filename:    file.Filename,
			ContentType: file.ContentType,
		}
		dst, err := create(info)
		if err != nil {
			return out, err
		}
		if dst == nil {
			return out, ErrNilWriter
		}
		source, err := file.Open()
		if err != nil {
			_ = closeIfCloser(dst)
			return out, err
		}
		n, copyErr := io.Copy(&limitWriter{writer: dst, remaining: maxBytes}, source)
		sourceErr := source.Close()
		dstErr := closeIfCloser(dst)
		if copyErr != nil {
			if errors.Is(copyErr, ErrBodyTooLarge) {
				return out, ErrBodyTooLarge
			}
			return out, copyErr
		}
		if sourceErr != nil {
			return out, sourceErr
		}
		if dstErr != nil {
			return out, dstErr
		}
		info.Size = n
		out = append(out, info)
	}
	return out, nil
}

// closeIfCloser closes w when it is also an io.Closer, so streamed files are
// flushed and released without forcing callers to wrap plain writers.
func closeIfCloser(w io.Writer) error {
	if closer, ok := w.(io.Closer); ok {
		return closer.Close()
	}
	return nil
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
