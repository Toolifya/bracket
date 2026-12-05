package http

import (
	"mime/multipart"
	"testing"
)

func TestFileDetectContentTypeDowngradesDeclaredHTML(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		header := make(map[string][]string)
		header["Content-Disposition"] = []string{`form-data; name="page"; filename="page.html"`}
		header["Content-Type"] = []string{"text/html; charset=utf-8"}
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte("<html><body>hi</body></html>")); err != nil {
			t.Fatal(err)
		}
	})
	file, err := ctx.FormFile("page")
	if err != nil {
		t.Fatalf("FormFile: %v", err)
	}
	kind, err := file.DetectContentType()
	if err != nil {
		t.Fatalf("DetectContentType: %v", err)
	}
	if kind != "application/octet-stream" {
		t.Fatalf("declared HTML kind = %q, want application/octet-stream", kind)
	}
}
