package websocket

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	bhttp "github.com/Toolifya/bracket/http"
)

const (
	testWebSocketKey    = "dGhlIHNhbXBsZSBub25jZQ=="
	testWebSocketAccept = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
)

func websocketServer(t *testing.T, upgrader *Upgrader) *httptest.Server {
	t.Helper()
	if upgrader == nil {
		upgrader = &DefaultUpgrader
	}
	router := bhttp.NewRouter()
	router.Get("/ws", func(c *bhttp.Context) error {
		conn, err := upgrader.Upgrade(c.Writer, c.Request)
		if err != nil {
			return err
		}
		defer conn.Close()
		for {
			kind, payload, err := conn.ReadMessage()
			if err != nil {
				return nil
			}
			if err := conn.WriteMessage(kind, payload); err != nil {
				return nil
			}
		}
	})
	server := httptest.NewServer(bhttp.NewKernel(router))
	t.Cleanup(server.Close)
	return server
}

func dialWebSocket(t *testing.T, server *httptest.Server) (net.Conn, *bufio.Reader, string) {
	t.Helper()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", parsed.Host)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, bufio.NewReader(conn), parsed.Host
}

func sendHandshake(t *testing.T, conn net.Conn, host, method, key, version string, extra map[string]string) {
	t.Helper()
	lines := []string{
		method + " /ws HTTP/1.1",
		"Host: " + host,
		"Upgrade: websocket",
		"Connection: keep-alive, Upgrade",
		"Sec-WebSocket-Key: " + key,
		"Sec-WebSocket-Version: " + version,
	}
	for name, value := range extra {
		lines = append(lines, name+": "+value)
	}
	if _, err := fmt.Fprint(conn, strings.Join(lines, "\r\n")+"\r\n\r\n"); err != nil {
		t.Fatalf("write handshake: %v", err)
	}
}

func readResponse(t *testing.T, reader *bufio.Reader) (int, stdhttp.Header) {
	t.Helper()
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read status line: %v", err)
	}
	parts := strings.SplitN(strings.TrimSpace(line), " ", 3)
	if len(parts) < 2 {
		t.Fatalf("status line = %q", line)
	}
	status, err := strconv.Atoi(parts[1])
	if err != nil {
		t.Fatalf("status = %q: %v", parts[1], err)
	}
	header := make(stdhttp.Header)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read header: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			t.Fatalf("malformed header = %q", line)
		}
		header.Add(strings.TrimSpace(name), strings.TrimSpace(value))
	}
	return status, header
}

func TestUpgradeEcho(t *testing.T) {
	server := websocketServer(t, &Upgrader{Subprotocols: []string{"chat"}})
	conn, reader, host := dialWebSocket(t, server)
	sendHandshake(t, conn, host, "GET", testWebSocketKey, "13", map[string]string{
		"Origin":                 "http://" + host,
		"Sec-WebSocket-Protocol": "superchat, chat",
	})

	status, header := readResponse(t, reader)
	if status != stdhttp.StatusSwitchingProtocols {
		t.Fatalf("status = %d, headers = %v", status, header)
	}
	if header.Get("Sec-WebSocket-Accept") != testWebSocketAccept {
		t.Fatalf("accept = %q", header.Get("Sec-WebSocket-Accept"))
	}
	if header.Get("Sec-WebSocket-Protocol") != "chat" {
		t.Fatalf("protocol = %q", header.Get("Sec-WebSocket-Protocol"))
	}

	if _, err := conn.Write(clientFrame(true, textFrame, []byte("hello"))); err != nil {
		t.Fatal(err)
	}
	fin, opcode, payload := parseServerFrame(t, reader)
	if !fin || opcode != textFrame || string(payload) != "hello" {
		t.Fatalf("echo = fin %v opcode %d payload %q", fin, opcode, payload)
	}

	if _, err := conn.Write(clientFrame(true, closeFrame, []byte{0x03, 0xe8})); err != nil {
		t.Fatal(err)
	}
	fin, opcode, payload = parseServerFrame(t, reader)
	if !fin || opcode != closeFrame || binary.BigEndian.Uint16(payload) != CloseNormalClosure {
		t.Fatalf("close = fin %v opcode %d payload %v", fin, opcode, payload)
	}
}

func TestUpgradeRejectsBadHandshake(t *testing.T) {
	server := websocketServer(t, nil)
	tests := []struct {
		name       string
		method     string
		key        string
		version    string
		extra      map[string]string
		wantStatus int
	}{
		{
			name:       "bad version",
			method:     "GET",
			key:        testWebSocketKey,
			version:    "12",
			wantStatus: stdhttp.StatusUpgradeRequired,
		},
		{
			name:       "bad key",
			method:     "GET",
			key:        "not-base64",
			version:    "13",
			wantStatus: stdhttp.StatusBadRequest,
		},
		{
			name:       "cross origin",
			method:     "GET",
			key:        testWebSocketKey,
			version:    "13",
			extra:      map[string]string{"Origin": "http://evil.example"},
			wantStatus: stdhttp.StatusForbidden,
		},
		{
			name:       "post",
			method:     "POST",
			key:        testWebSocketKey,
			version:    "13",
			wantStatus: stdhttp.StatusMethodNotAllowed,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conn, reader, host := dialWebSocket(t, server)
			sendHandshake(t, conn, host, test.method, test.key, test.version, test.extra)
			status, _ := readResponse(t, reader)
			if status != test.wantStatus {
				t.Fatalf("status = %d, want %d", status, test.wantStatus)
			}
		})
	}
}

func TestUpgradeCheckOriginOverride(t *testing.T) {
	server := websocketServer(t, &Upgrader{
		CheckOrigin: func(*stdhttp.Request) bool { return true },
	})
	conn, reader, host := dialWebSocket(t, server)
	sendHandshake(t, conn, host, "GET", testWebSocketKey, "13", map[string]string{
		"Origin": "https://cdn.example",
	})
	status, _ := readResponse(t, reader)
	if status != stdhttp.StatusSwitchingProtocols {
		t.Fatalf("status = %d", status)
	}
}

func TestUpgradeNilArguments(t *testing.T) {
	var upgrader Upgrader
	if _, err := upgrader.Upgrade(nil, nil); err == nil {
		t.Fatal("nil upgrade succeeded")
	}
}
