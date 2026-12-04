package http

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	stdhttp "net/http"
	"os"
	"path"
	"strings"
)

// Static serves GET and HEAD requests under prefix from dir. Paths are
// resolved with os.Root, so ".." segments and symlinks cannot escape dir.
// Directory listings are disabled; a directory serves its index.html. The
// directory is opened once and kept for the router's lifetime. It panics on an
// empty prefix, an empty directory or an unreadable directory, matching the
// programming-error behaviour of Router.Handle.
func (r *Router) Static(prefix, dir string) *Router {
	if dir == "" {
		panic("http: static directory is empty")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		panic("http: static directory: " + err.Error())
	}

	prefix = normalizeStaticPrefix(prefix)
	handler := func(c *Context) error {
		return serveStaticDir(c, root)
	}
	return r.staticRoute(prefix, handler)
}

// StaticFS is Static for an fs.FS such as embed.FS. Files are read through the
// filesystem and served with the same ETag and range support as Static.
func (r *Router) StaticFS(prefix string, fsys fs.FS) *Router {
	if fsys == nil {
		panic("http: nil static fs")
	}
	prefix = normalizeStaticPrefix(prefix)
	handler := func(c *Context) error {
		return serveStaticFS(c, fsys)
	}
	return r.staticRoute(prefix, handler)
}

func (r *Router) staticRoute(prefix string, handler HandlerFunc) *Router {
	pattern := prefix + "/{path...}"
	if prefix == "/" {
		pattern = "/{path...}"
	}
	r.Handle(MethodGet, pattern, handler)
	return r
}

func normalizeStaticPrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		panic("http: static prefix is empty")
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	return path.Clean(prefix)
}

func serveStaticDir(c *Context, root *os.Root) error {
	if c == nil {
		return ErrNilContext
	}
	if c.Request == nil {
		return ErrNilRequest
	}

	raw := c.Param("path")
	relative := cleanStaticPath(raw)
	switch {
	case relative == "":
		relative = "index.html"
	case strings.HasSuffix(raw, "/"):
		relative = path.Join(relative, "index.html")
	}

	file, name, info, err := openStaticFile(root, relative)
	if err != nil {
		return NotFound("")
	}
	defer file.Close()
	if info.IsDir() {
		return NotFound("")
	}

	c.Writer.Header().Set("ETag", staticETag(info))
	stdhttp.ServeContent(c.Writer, c.Request, name, info.ModTime(), file)
	return nil
}

func serveStaticFS(c *Context, fsys fs.FS) error {
	if c == nil {
		return ErrNilContext
	}
	if c.Request == nil {
		return ErrNilRequest
	}

	raw := c.Param("path")
	relative := cleanStaticPath(raw)
	switch {
	case relative == "":
		relative = "index.html"
	case strings.HasSuffix(raw, "/"):
		relative = path.Join(relative, "index.html")
	}

	info, err := fs.Stat(fsys, relative)
	if err == nil && info.IsDir() {
		relative = path.Join(relative, "index.html")
		info, err = fs.Stat(fsys, relative)
	}
	if err != nil || info.IsDir() {
		return NotFound("")
	}
	data, err := fs.ReadFile(fsys, relative)
	if err != nil {
		return NotFound("")
	}

	c.Writer.Header().Set("ETag", staticETagFS(info, int64(len(data))))
	stdhttp.ServeContent(c.Writer, c.Request, relative, info.ModTime(), bytes.NewReader(data))
	return nil
}

func openStaticFile(root *os.Root, relative string) (*os.File, string, os.FileInfo, error) {
	file, err := root.Open(relative)
	if err != nil {
		return nil, "", nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, "", nil, err
	}
	if !info.IsDir() {
		return file, relative, info, nil
	}
	file.Close()

	index := path.Join(relative, "index.html")
	file, err = root.Open(index)
	if err != nil {
		return nil, "", nil, err
	}
	info, err = file.Stat()
	if err != nil {
		file.Close()
		return nil, "", nil, err
	}
	if info.IsDir() {
		file.Close()
		return nil, "", nil, errors.New("http: static index is a directory")
	}
	return file, index, info, nil
}

func cleanStaticPath(raw string) string {
	raw = strings.ReplaceAll(raw, "\\", "/")
	cleaned := path.Clean("/" + raw)
	cleaned = strings.TrimPrefix(cleaned, "/")
	if cleaned == "." {
		return ""
	}
	return cleaned
}

func staticETag(info os.FileInfo) string {
	return fmt.Sprintf("\"%x-%x\"", info.ModTime().UnixNano(), info.Size())
}

func staticETagFS(info fs.FileInfo, size int64) string {
	return fmt.Sprintf("\"%x-%x\"", info.ModTime().UnixNano(), size)
}
