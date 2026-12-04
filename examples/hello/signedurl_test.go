package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestExampleSignedURL(t *testing.T) {
	signRecorder := serve(http.MethodGet, "/sign", "", nil)
	if signRecorder.Code != http.StatusOK {
		t.Fatalf("sign status = %d, body = %q", signRecorder.Code, signRecorder.Body.String())
	}
	var payload struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(signRecorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode sign response: %v", err)
	}
	if payload.URL == "" {
		t.Fatal("signed URL is empty")
	}

	signed := serve(http.MethodGet, payload.URL, "", nil)
	if signed.Code != http.StatusOK || signed.Body.String() != "episode-1.mp4" {
		t.Fatalf("signed response = %d %q", signed.Code, signed.Body.String())
	}

	unsigned := serve(http.MethodGet, "/media/episode-1.mp4", "", nil)
	if unsigned.Code != http.StatusForbidden {
		t.Fatalf("unsigned status = %d, want 403", unsigned.Code)
	}
}
