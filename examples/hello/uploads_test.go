package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func multipartUpload(t *testing.T, filename, content string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("avatar", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/uploads", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	http.NewKernel(testRouter()).ServeHTTP(recorder, request)
	return recorder
}

func TestExampleUpload(t *testing.T) {
	recorder := multipartUpload(t, "../../avatar.png", "hello")
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{
		`"name":"avatar.png"`,
		`"size":5`,
		`"saved":"avatar.png"`,
		`"content_type":"application/octet-stream"`,
	} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}
}

func TestExampleUploadMissing(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("name", "ada"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/uploads", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	http.NewKernel(testRouter()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func tinyPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 90, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestExampleGallery(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, item := range []struct {
		name   string
		width  int
		height int
	}{
		{"a.png", 12, 8},
		{"b.png", 20, 10},
	} {
		part, err := writer.CreateFormFile("images", item.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(tinyPNG(t, item.width, item.height)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/uploads/gallery", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	http.NewKernel(testRouter()).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{
		`"name":"a.png"`,
		`"width":12`,
		`"height":8`,
		`"format":"png"`,
		`"name":"b.png"`,
		`"width":20`,
		`"height":10`,
	} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}
}

func TestExampleGalleryEmpty(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("name", "ada"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/uploads/gallery", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	http.NewKernel(testRouter()).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}
