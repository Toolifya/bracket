package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/middleware"
)

func TestExampleWebSocket(t *testing.T) {
	kernel := http.NewKernel(testRouter())
	kernel.Use(middleware.Compress())
	server := httptest.NewServer(kernel)
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", parsed.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reader := bufio.NewReader(conn)

	const key = "dGhlIHNhbXBsZSBub25jZQ=="
	if _, err := fmt.Fprintf(conn,
		"GET /ws HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"+
			"Sec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nAccept-Encoding: gzip\r\n\r\n",
		parsed.Host, key); err != nil {
		t.Fatal(err)
	}
	response, err := stdhttp.ReadResponse(reader, &stdhttp.Request{Method: stdhttp.MethodGet})
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != stdhttp.StatusSwitchingProtocols {
		t.Fatalf("status = %d", response.StatusCode)
	}

	payload := []byte("hello")
	mask := [4]byte{1, 2, 3, 4}
	frame := []byte{0x81, 0x80 | byte(len(payload))}
	frame = append(frame, mask[:]...)
	for index, value := range payload {
		frame = append(frame, value^mask[index&3])
	}
	if _, err := conn.Write(frame); err != nil {
		t.Fatal(err)
	}

	var header [2]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		t.Fatal(err)
	}
	if header[0] != 0x81 || header[1]&0x80 != 0 || int(header[1]&0x7f) != len(payload) {
		t.Fatalf("echo header = %v", header)
	}
	echo := make([]byte, len(payload))
	if _, err := io.ReadFull(reader, echo); err != nil {
		t.Fatal(err)
	}
	if string(echo) != "hello" {
		t.Fatalf("echo = %q", echo)
	}

	closePayload := []byte{0x03, 0xe8}
	closeFrame := []byte{0x88, 0x80 | byte(len(closePayload))}
	closeFrame = append(closeFrame, mask[:]...)
	for index, value := range closePayload {
		closeFrame = append(closeFrame, value^mask[index&3])
	}
	if _, err := conn.Write(closeFrame); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		t.Fatal(err)
	}
	if header[0]&0x0f != 0x8 {
		t.Fatalf("close opcode = %d", header[0]&0x0f)
	}
	length := int(header[1] & 0x7f)
	closeEcho := make([]byte, length)
	if _, err := io.ReadFull(reader, closeEcho); err != nil {
		t.Fatal(err)
	}
	if binary.BigEndian.Uint16(closeEcho) != 1000 {
		t.Fatalf("close code = %d", binary.BigEndian.Uint16(closeEcho))
	}
}
