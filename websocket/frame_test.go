package websocket

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func bufferConn(input []byte, readLimit int64) (*Conn, *bytes.Buffer) {
	if readLimit <= 0 {
		readLimit = DefaultReadLimit
	}
	output := &bytes.Buffer{}
	return &Conn{
		reader:    bufio.NewReader(bytes.NewReader(input)),
		writer:    bufio.NewWriter(output),
		readLimit: readLimit,
	}, output
}

func clientFrame(fin bool, opcode byte, payload []byte) []byte {
	return buildClientFrame(fin, opcode, payload, true, 0)
}

func buildClientFrame(fin bool, opcode byte, payload []byte, masked bool, rsv byte) []byte {
	first := opcode | rsv
	if fin {
		first |= 0x80
	}
	header := []byte{first}
	maskBit := byte(0)
	if masked {
		maskBit = 0x80
	}
	length := len(payload)
	switch {
	case length <= 125:
		header = append(header, maskBit|byte(length))
	case length <= 65535:
		header = append(header, maskBit|126, 0, 0)
		binary.BigEndian.PutUint16(header[len(header)-2:], uint16(length))
	default:
		header = append(header, maskBit|127, 0, 0, 0, 0, 0, 0, 0, 0)
		binary.BigEndian.PutUint64(header[len(header)-8:], uint64(length))
	}
	if !masked {
		return append(header, payload...)
	}
	mask := [4]byte{0x01, 0x02, 0x03, 0x04}
	header = append(header, mask[:]...)
	for index, value := range payload {
		header = append(header, value^mask[index&3])
	}
	return header
}

func parseServerFrame(t *testing.T, r io.Reader) (bool, byte, []byte) {
	t.Helper()
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		t.Fatalf("read header: %v", err)
	}
	if header[1]&0x80 != 0 {
		t.Fatal("server frame is masked")
	}
	length := int64(header[1] & 0x7f)
	switch length {
	case 126:
		var extended [2]byte
		if _, err := io.ReadFull(r, extended[:]); err != nil {
			t.Fatalf("read extended length: %v", err)
		}
		length = int64(binary.BigEndian.Uint16(extended[:]))
	case 127:
		var extended [8]byte
		if _, err := io.ReadFull(r, extended[:]); err != nil {
			t.Fatalf("read extended length: %v", err)
		}
		length = int64(binary.BigEndian.Uint64(extended[:]))
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		t.Fatalf("read payload: %v", err)
	}
	return header[0]&0x80 != 0, header[0] & 0x0f, payload
}

func TestReadTextAndBinary(t *testing.T) {
	input := append(clientFrame(true, textFrame, []byte("hello")), clientFrame(true, binaryFrame, []byte{1, 2, 3})...)
	conn, _ := bufferConn(input, 0)

	kind, payload, err := conn.ReadMessage()
	if err != nil || kind != TextMessage || string(payload) != "hello" {
		t.Fatalf("text = %d %q %v", kind, payload, err)
	}
	kind, payload, err = conn.ReadMessage()
	if err != nil || kind != BinaryMessage || !bytes.Equal(payload, []byte{1, 2, 3}) {
		t.Fatalf("binary = %d %v %v", kind, payload, err)
	}
}

func TestReadFragmentedMessage(t *testing.T) {
	input := clientFrame(false, textFrame, []byte("hel"))
	input = append(input, clientFrame(false, continuationFrame, []byte("lo "))...)
	input = append(input, clientFrame(true, continuationFrame, []byte("world"))...)
	conn, _ := bufferConn(input, 0)

	kind, payload, err := conn.ReadMessage()
	if err != nil || kind != TextMessage || string(payload) != "hello world" {
		t.Fatalf("message = %d %q %v", kind, payload, err)
	}
}

func TestReadPingWritesPong(t *testing.T) {
	input := append(clientFrame(true, pingFrame, []byte("hi")), clientFrame(true, textFrame, []byte("ok"))...)
	conn, output := bufferConn(input, 0)

	kind, payload, err := conn.ReadMessage()
	if err != nil || kind != TextMessage || string(payload) != "ok" {
		t.Fatalf("message = %d %q %v", kind, payload, err)
	}
	fin, opcode, pong := parseServerFrame(t, output)
	if !fin || opcode != pongFrame || string(pong) != "hi" {
		t.Fatalf("pong = fin %v opcode %d payload %q", fin, opcode, pong)
	}
}

func TestReadClose(t *testing.T) {
	payload := append([]byte{0x03, 0xe8}, []byte("bye")...)
	conn, output := bufferConn(clientFrame(true, closeFrame, payload), 0)

	_, _, err := conn.ReadMessage()
	var closeErr *CloseError
	if !errors.As(err, &closeErr) || closeErr.Code != CloseNormalClosure || closeErr.Text != "bye" {
		t.Fatalf("close error = %v", err)
	}
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("close error does not match ErrClosed: %v", err)
	}
	fin, opcode, echo := parseServerFrame(t, output)
	if !fin || opcode != closeFrame || binary.BigEndian.Uint16(echo) != CloseNormalClosure {
		t.Fatalf("close echo = fin %v opcode %d payload %v", fin, opcode, echo)
	}
	if err := conn.WriteText("after"); !errors.Is(err, ErrClosed) {
		t.Fatalf("write after close = %v", err)
	}
}

func TestReadProtocolErrors(t *testing.T) {
	one := []byte("x")
	tests := []struct {
		name  string
		input []byte
	}{
		{"unmasked", buildClientFrame(true, textFrame, one, false, 0)},
		{"rsv", buildClientFrame(true, textFrame, one, true, 0x40)},
		{"invalid opcode", buildClientFrame(true, 0x3, one, true, 0)},
		{"fragmented control", buildClientFrame(false, pingFrame, one, true, 0)},
		{"control too large", buildClientFrame(true, pingFrame, make([]byte, 126), true, 0)},
		{"unexpected continuation", clientFrame(true, continuationFrame, one)},
		{"new data during fragment", append(clientFrame(false, textFrame, one), clientFrame(true, textFrame, one)...)},
		{"close one byte", clientFrame(true, closeFrame, []byte{0x03})},
		{"reserved close code", clientFrame(true, closeFrame, []byte{0x03, 0xed})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conn, output := bufferConn(test.input, 0)
			if _, _, err := conn.ReadMessage(); !errors.Is(err, ErrProtocol) {
				t.Fatalf("error = %v, want ErrProtocol", err)
			}
			_, opcode, payload := parseServerFrame(t, output)
			if opcode != closeFrame || binary.BigEndian.Uint16(payload) != CloseProtocolError {
				t.Fatalf("close = opcode %d payload %v", opcode, payload)
			}
		})
	}
}

func TestReadInvalidUTF8(t *testing.T) {
	conn, output := bufferConn(clientFrame(true, textFrame, []byte{0xff}), 0)
	if _, _, err := conn.ReadMessage(); !errors.Is(err, ErrInvalidText) {
		t.Fatalf("error = %v, want ErrInvalidText", err)
	}
	_, opcode, payload := parseServerFrame(t, output)
	if opcode != closeFrame || binary.BigEndian.Uint16(payload) != CloseInvalidFramePayloadData {
		t.Fatalf("close = opcode %d payload %v", opcode, payload)
	}
}

func TestReadLimit(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		limit int64
	}{
		{"single frame", clientFrame(true, textFrame, []byte("hello")), 4},
		{"fragments", append(clientFrame(false, textFrame, []byte("abc")), clientFrame(true, continuationFrame, []byte("de"))...), 4},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			conn, output := bufferConn(test.input, test.limit)
			if _, _, err := conn.ReadMessage(); !errors.Is(err, ErrReadLimit) {
				t.Fatalf("error = %v, want ErrReadLimit", err)
			}
			_, opcode, payload := parseServerFrame(t, output)
			if opcode != closeFrame || binary.BigEndian.Uint16(payload) != CloseMessageTooBig {
				t.Fatalf("close = opcode %d payload %v", opcode, payload)
			}
		})
	}
}

func TestWriteMessages(t *testing.T) {
	output := &bytes.Buffer{}
	conn := &Conn{writer: bufio.NewWriter(output), readLimit: DefaultReadLimit}

	if err := conn.WriteText("hello"); err != nil {
		t.Fatal(err)
	}
	fin, opcode, payload := parseServerFrame(t, output)
	if !fin || opcode != textFrame || string(payload) != "hello" {
		t.Fatalf("text = fin %v opcode %d payload %q", fin, opcode, payload)
	}

	if err := conn.WriteBinary([]byte{1, 2}); err != nil {
		t.Fatal(err)
	}
	fin, opcode, payload = parseServerFrame(t, output)
	if !fin || opcode != binaryFrame || !bytes.Equal(payload, []byte{1, 2}) {
		t.Fatalf("binary = fin %v opcode %d payload %v", fin, opcode, payload)
	}

	if err := conn.WritePing([]byte("p")); err != nil {
		t.Fatal(err)
	}
	fin, opcode, payload = parseServerFrame(t, output)
	if !fin || opcode != pingFrame || string(payload) != "p" {
		t.Fatalf("ping = fin %v opcode %d payload %q", fin, opcode, payload)
	}
}

func TestWriteExtendedLengths(t *testing.T) {
	for _, size := range []int{126, 65536} {
		output := &bytes.Buffer{}
		conn := &Conn{writer: bufio.NewWriter(output)}
		payload := make([]byte, size)
		if err := conn.writeFrameLocked(binaryFrame, payload); err != nil {
			t.Fatal(err)
		}
		fin, opcode, got := parseServerFrame(t, output)
		if !fin || opcode != binaryFrame || len(got) != size {
			t.Fatalf("size %d: fin %v opcode %d len %d", size, fin, opcode, len(got))
		}
	}
}

func TestWriteErrors(t *testing.T) {
	conn := &Conn{writer: bufio.NewWriter(&bytes.Buffer{})}
	if err := conn.WriteMessage(pingFrame, nil); !errors.Is(err, ErrInvalidMessageType) {
		t.Fatalf("control write = %v", err)
	}
	if err := conn.WriteMessage(TextMessage, []byte{0xff}); !errors.Is(err, ErrInvalidText) {
		t.Fatalf("invalid text = %v", err)
	}
	if err := conn.WritePing(make([]byte, 126)); !errors.Is(err, ErrControlTooLarge) {
		t.Fatalf("large ping = %v", err)
	}
	if err := conn.CloseWithCode(CloseNoStatusReceived, ""); !errors.Is(err, ErrInvalidCloseCode) {
		t.Fatalf("invalid close code = %v", err)
	}
	if err := conn.CloseWithCode(CloseNormalClosure, string(make([]byte, 124))); !errors.Is(err, ErrControlTooLarge) {
		t.Fatalf("long close reason = %v", err)
	}
}

func TestCloseWritesCloseFrame(t *testing.T) {
	output := &bytes.Buffer{}
	conn := &Conn{writer: bufio.NewWriter(output)}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	fin, opcode, payload := parseServerFrame(t, output)
	if !fin || opcode != closeFrame || binary.BigEndian.Uint16(payload) != CloseNormalClosure {
		t.Fatalf("close = fin %v opcode %d payload %v", fin, opcode, payload)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("second close = %v", err)
	}
}
