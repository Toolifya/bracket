package http

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func multipartContext(t *testing.T, method, target string, build func(*multipart.Writer)) (*Context, *httptest.ResponseRecorder) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	build(writer)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, target, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	return NewContext(recorder, request), recorder
}

func writeFile(t *testing.T, writer *multipart.Writer, field, filename, content string) {
	t.Helper()
	part, err := writer.CreateFormFile(field, filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, content); err != nil {
		t.Fatal(err)
	}
}

func TestContextBindFormMultipart(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/?name=query", func(writer *multipart.Writer) {
		_ = writer.WriteField("name", "body")
		_ = writer.WriteField("tags", "go")
		writeFile(t, writer, "avatar", "avatar.png", "hello")
	})

	var input formBindInput
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("BindForm: %v", err)
	}
	if input.Name != "body" {
		t.Fatalf("name = %q, want body precedence", input.Name)
	}
	if len(input.Tags) != 1 || input.Tags[0] != "go" {
		t.Fatalf("tags = %v", input.Tags)
	}

	file, err := ctx.FormFile("avatar")
	if err != nil {
		t.Fatalf("FormFile: %v", err)
	}
	if file.Name != "avatar" || file.Filename != "avatar.png" || file.Size != 5 {
		t.Fatalf("file = %+v", file)
	}
	if file.ContentType != "application/octet-stream" {
		t.Fatalf("content type = %q", file.ContentType)
	}
	data, err := file.Bytes(0)
	if err != nil || string(data) != "hello" {
		t.Fatalf("Bytes = %q, %v", data, err)
	}
}

func TestContextFormFileMissing(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		_ = writer.WriteField("name", "ada")
	})
	if _, err := ctx.FormFile("missing"); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("err = %v, want ErrFileNotFound", err)
	}
	if got := AsError(ErrFileNotFound); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, want %d", got.Status, StatusBadRequest)
	}

	plain, _ := newTestContext(MethodGet, "/?name=ada", "")
	if _, err := plain.FormFile("avatar"); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("plain err = %v, want ErrFileNotFound", err)
	}
}

func TestContextFormFilesMultiple(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "A")
		writeFile(t, writer, "docs", "b.txt", "B")
	})
	files, err := ctx.FormFiles("docs")
	if err != nil {
		t.Fatalf("FormFiles: %v", err)
	}
	if len(files) != 2 || files[0].Filename != "a.txt" || files[1].Filename != "b.txt" {
		t.Fatalf("files = %+v", files)
	}
}

func TestContextMultipartCaching(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		_ = writer.WriteField("name", "ada")
		writeFile(t, writer, "avatar", "a.png", "x")
	})
	form, err := ctx.MultipartForm()
	if err != nil || form == nil {
		t.Fatalf("MultipartForm = %v, %v", form, err)
	}

	// The body is already consumed; BindForm must reuse the cached parse.
	var input formBindInput
	if err := ctx.BindForm(&input); err != nil {
		t.Fatalf("BindForm after MultipartForm: %v", err)
	}
	if input.Name != "ada" {
		t.Fatalf("name = %q", input.Name)
	}

	second, err := ctx.MultipartForm()
	if err != nil || second != form {
		t.Fatalf("cached form mismatch: %v", err)
	}
}

func TestContextMultipartLimit(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	writeFile(t, writer, "avatar", "a.bin", strings.Repeat("x", 4096))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(MethodPost, "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	ctx := NewContext(httptest.NewRecorder(), request)

	var input formBindInput
	if err := ctx.BindFormLimit(&input, 128); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge", err)
	}
	if got := AsError(ErrBodyTooLarge); got.Status != StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", got.Status, StatusRequestEntityTooLarge)
	}
}

func TestContextParseMultipartFormContentType(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "name=ada")
	ctx.Request.Header.Set("Content-Type", formContentType)
	if _, err := ctx.ParseMultipartForm(0); !errors.Is(err, ErrUnsupportedFormContentType) {
		t.Fatalf("err = %v, want ErrUnsupportedFormContentType", err)
	}
	if got := AsError(ErrUnsupportedFormContentType); got.Status != StatusUnsupportedMediaType {
		t.Fatalf("status = %d", got.Status)
	}
}

func TestContextBindFormMultipartMalformed(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "not really multipart")
	ctx.Request.Header.Set("Content-Type", "multipart/form-data; boundary=xyz")
	var input formBindInput
	err := ctx.BindForm(&input)
	if err == nil {
		t.Fatal("expected malformed multipart error")
	}
	if got := AsError(err); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, err = %v", got.Status, err)
	}
}

func TestFileSanitizeAndSave(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "avatar", "../../etc/passwd", "secret")
		writeFile(t, writer, "backup", `..\..\note.txt`, "note")
	})

	file, err := ctx.FormFile("avatar")
	if err != nil {
		t.Fatal(err)
	}
	if file.Filename != "passwd" {
		t.Fatalf("filename = %q, want passwd", file.Filename)
	}
	dir := t.TempDir()
	path, err := file.Save(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dir || filepath.Base(path) != "passwd" {
		t.Fatalf("path = %q, want inside %q", path, dir)
	}
	saved, err := os.ReadFile(path)
	if err != nil || string(saved) != "secret" {
		t.Fatalf("saved = %q, %v", saved, err)
	}
	if _, err := file.Save(dir); err == nil {
		t.Fatal("second Save should refuse to overwrite")
	}
	if _, err := file.Save(""); err == nil {
		t.Fatal("Save with empty dir should fail")
	}

	backup, err := ctx.FormFile("backup")
	if err != nil {
		t.Fatal(err)
	}
	if backup.Filename != "note.txt" {
		t.Fatalf("backup filename = %q", backup.Filename)
	}

	for input, want := range map[string]string{
		"":            "upload",
		".":           "upload",
		"..":          "upload",
		"a/b/c.txt":   "c.txt",
		"/etc/hosts":  "hosts",
		"ev\x00il.sh": "evil.sh",
	} {
		if got := safeFilename(input); got != want {
			t.Errorf("safeFilename(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestFileDetectContentType(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "text", "a.txt", "hello world")
		writeFile(t, writer, "html", "a.html", "<html><body>hi</body></html>")
		writeFile(t, writer, "empty", "e.bin", "")
	})

	text, err := ctx.FormFile("text")
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := text.DetectContentType(); err != nil || !strings.HasPrefix(kind, "text/plain") {
		t.Fatalf("text type = %q, %v", kind, err)
	}

	html, err := ctx.FormFile("html")
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := html.DetectContentType(); err != nil || kind != "application/octet-stream" {
		t.Fatalf("html type = %q, %v, want octet-stream", kind, err)
	}

	empty, err := ctx.FormFile("empty")
	if err != nil {
		t.Fatal(err)
	}
	if empty.Size != 0 {
		t.Fatalf("empty size = %d", empty.Size)
	}
	if kind, err := empty.DetectContentType(); err != nil || kind != "application/octet-stream" {
		t.Fatalf("empty type = %q, %v", kind, err)
	}
}

func TestFileNilReceiver(t *testing.T) {
	var file *File
	if _, err := file.Open(); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("Open = %v", err)
	}
	if _, err := file.Bytes(0); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("Bytes = %v", err)
	}
	if _, err := file.DetectContentType(); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("DetectContentType = %v", err)
	}
	if _, err := file.Save(t.TempDir()); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("Save = %v", err)
	}
}
