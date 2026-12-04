// Package websocket implements the server side of the WebSocket protocol
// (RFC 6455) with the Go standard library only.
//
// The package handles the HTTP/1.1 upgrade handshake, frame parsing, masking,
// fragmentation, ping/pong replies and the close handshake. It does not
// include a client. HTTP/2 WebSocket (RFC 8441) is not supported because
// net/http does not expose connection hijacking for HTTP/2 streams.
package websocket

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	bhttp "github.com/Toolifya/bracket/http"
)

// DefaultReadLimit bounds a single message when Upgrader.ReadLimit is zero.
const DefaultReadLimit int64 = 1 << 20

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// MessageType is a WebSocket data message type.
type MessageType int

const (
	// TextMessage is a UTF-8 text message.
	TextMessage MessageType = 1
	// BinaryMessage is a binary message.
	BinaryMessage MessageType = 2
)

// WebSocket close codes defined by RFC 6455.
const (
	CloseNormalClosure           = 1000
	CloseGoingAway               = 1001
	CloseProtocolError           = 1002
	CloseUnsupportedData         = 1003
	CloseNoStatusReceived        = 1005
	CloseAbnormalClosure         = 1006
	CloseInvalidFramePayloadData = 1007
	ClosePolicyViolation         = 1008
	CloseMessageTooBig           = 1009
	CloseMandatoryExtension      = 1010
	CloseInternalServerErr       = 1011
	CloseServiceRestart          = 1012
	CloseTryAgainLater           = 1013
	CloseTLSHandshake            = 1015
)

var (
	// ErrClosed is returned when the WebSocket connection is closed.
	ErrClosed = errors.New("websocket: connection closed")
	// ErrProtocol is returned when a peer sends an invalid frame.
	ErrProtocol = errors.New("websocket: protocol error")
	// ErrReadLimit is returned when a message exceeds the read limit.
	ErrReadLimit = errors.New("websocket: read limit exceeded")
	// ErrInvalidMessageType is returned for non-data message types.
	ErrInvalidMessageType = errors.New("websocket: invalid message type")
	// ErrInvalidText is returned for invalid UTF-8 text messages.
	ErrInvalidText = errors.New("websocket: text message is not valid UTF-8")
	// ErrControlTooLarge is returned for control payloads above 125 bytes.
	ErrControlTooLarge = errors.New("websocket: control payload too large")
	// ErrInvalidCloseCode is returned for reserved or out-of-range close codes.
	ErrInvalidCloseCode = errors.New("websocket: invalid close code")
)

// CloseError reports a close frame received from the peer.
type CloseError struct {
	Code int
	Text string
}

// Error implements error.
func (e *CloseError) Error() string {
	if e.Text == "" {
		return fmt.Sprintf("websocket: close %d", e.Code)
	}
	return fmt.Sprintf("websocket: close %d: %s", e.Code, e.Text)
}

// Is reports a close as ErrClosed.
func (e *CloseError) Is(target error) bool {
	return target == ErrClosed
}

// Upgrader performs the WebSocket handshake.
type Upgrader struct {
	// ReadLimit bounds a single message in bytes. Zero uses DefaultReadLimit.
	ReadLimit int64
	// Subprotocols lists supported subprotocols. The first client-offered
	// value that appears in this list is selected.
	Subprotocols []string
	// CheckOrigin validates the Origin header. Nil allows requests without an
	// Origin and requires the Origin host to match the request Host.
	CheckOrigin func(*http.Request) bool
}

// DefaultUpgrader uses the default read limit and same-host origin policy.
var DefaultUpgrader = Upgrader{}

// Upgrade validates an HTTP/1.1 WebSocket handshake, hijacks the connection
// and returns the established connection. On failure it returns a bracket HTTP
// error without hijacking, so handlers can return the error directly.
func (u *Upgrader) Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	if w == nil || r == nil {
		return nil, bhttp.Internal("websocket: nil request or writer")
	}
	if r.Method != http.MethodGet {
		return nil, bhttp.MethodNotAllowed("websocket: GET required")
	}
	if !headerHasToken(r.Header, "Connection", "upgrade") {
		return nil, bhttp.BadRequest("websocket: missing Connection: Upgrade")
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return nil, bhttp.BadRequest("websocket: missing Upgrade: websocket")
	}
	if strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		return nil, bhttp.NewError(http.StatusUpgradeRequired, "websocket: unsupported version")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if !validWebSocketKey(key) {
		return nil, bhttp.BadRequest("websocket: invalid Sec-WebSocket-Key")
	}
	if !u.checkOrigin(r) {
		return nil, bhttp.Forbidden("websocket: origin not allowed")
	}
	protocol := u.selectSubprotocol(r.Header.Values("Sec-WebSocket-Protocol"))

	conn, readWriter, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return nil, bhttp.Internal("websocket: hijack failed").With(err)
	}
	if _, err := fmt.Fprintf(readWriter,
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n", acceptKey(key)); err != nil {
		_ = conn.Close()
		return nil, bhttp.Internal("websocket: handshake write failed").With(err)
	}
	if protocol != "" {
		if _, err := fmt.Fprintf(readWriter, "Sec-WebSocket-Protocol: %s\r\n", protocol); err != nil {
			_ = conn.Close()
			return nil, bhttp.Internal("websocket: handshake write failed").With(err)
		}
	}
	if _, err := fmt.Fprint(readWriter, "\r\n"); err != nil {
		_ = conn.Close()
		return nil, bhttp.Internal("websocket: handshake write failed").With(err)
	}
	if err := readWriter.Flush(); err != nil {
		_ = conn.Close()
		return nil, bhttp.Internal("websocket: handshake write failed").With(err)
	}

	readLimit := u.ReadLimit
	if readLimit <= 0 {
		readLimit = DefaultReadLimit
	}
	return &Conn{
		conn:        conn,
		reader:      readWriter.Reader,
		writer:      readWriter.Writer,
		readLimit:   readLimit,
		subprotocol: protocol,
	}, nil
}

// Conn is an established WebSocket connection. Reads must be performed by one
// goroutine at a time; writes are safe for concurrent use.
type Conn struct {
	conn        net.Conn
	reader      *bufio.Reader
	writer      *bufio.Writer
	readLimit   int64
	subprotocol string

	writeMu sync.Mutex
	closed  bool
}

// Subprotocol returns the negotiated subprotocol, or an empty string.
func (c *Conn) Subprotocol() string {
	if c == nil {
		return ""
	}
	return c.subprotocol
}

// RemoteAddr returns the peer address.
func (c *Conn) RemoteAddr() net.Addr {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.RemoteAddr()
}

// LocalAddr returns the local address.
func (c *Conn) LocalAddr() net.Addr {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.LocalAddr()
}

// SetReadDeadline sets the read deadline.
func (c *Conn) SetReadDeadline(t time.Time) error {
	if c == nil || c.conn == nil {
		return ErrClosed
	}
	return c.conn.SetReadDeadline(t)
}

// SetWriteDeadline sets the write deadline.
func (c *Conn) SetWriteDeadline(t time.Time) error {
	if c == nil || c.conn == nil {
		return ErrClosed
	}
	return c.conn.SetWriteDeadline(t)
}

// SetDeadline sets both read and write deadlines.
func (c *Conn) SetDeadline(t time.Time) error {
	if c == nil || c.conn == nil {
		return ErrClosed
	}
	return c.conn.SetDeadline(t)
}

// ReadMessage reads the next text or binary message. Control frames are
// handled internally. A close frame is answered and returned as *CloseError.
func (c *Conn) ReadMessage() (MessageType, []byte, error) {
	if c == nil || c.reader == nil {
		return 0, nil, ErrClosed
	}
	var (
		messageType MessageType
		fragmented  bool
		buffer      []byte
	)
	for {
		fr, err := c.readFrame()
		if err != nil {
			switch {
			case errors.Is(err, ErrProtocol):
				c.fail(CloseProtocolError, "protocol error")
				return 0, nil, ErrProtocol
			case errors.Is(err, ErrReadLimit):
				c.fail(CloseMessageTooBig, "message too large")
				return 0, nil, ErrReadLimit
			case errors.Is(err, io.EOF):
				c.abort()
				return 0, nil, ErrClosed
			default:
				c.abort()
				return 0, nil, err
			}
		}

		switch fr.opcode {
		case textFrame, binaryFrame:
			if fragmented {
				c.fail(CloseProtocolError, "unexpected data frame")
				return 0, nil, ErrProtocol
			}
			if !fr.fin {
				messageType = MessageType(fr.opcode)
				fragmented = true
				buffer = fr.payload
				if int64(len(buffer)) > c.readLimit {
					c.fail(CloseMessageTooBig, "message too large")
					return 0, nil, ErrReadLimit
				}
				continue
			}
			if int64(len(fr.payload)) > c.readLimit {
				c.fail(CloseMessageTooBig, "message too large")
				return 0, nil, ErrReadLimit
			}
			if fr.opcode == textFrame && !utf8.Valid(fr.payload) {
				c.fail(CloseInvalidFramePayloadData, "invalid UTF-8")
				return 0, nil, ErrInvalidText
			}
			return MessageType(fr.opcode), fr.payload, nil

		case continuationFrame:
			if !fragmented {
				c.fail(CloseProtocolError, "unexpected continuation frame")
				return 0, nil, ErrProtocol
			}
			if int64(len(buffer))+int64(len(fr.payload)) > c.readLimit {
				c.fail(CloseMessageTooBig, "message too large")
				return 0, nil, ErrReadLimit
			}
			buffer = append(buffer, fr.payload...)
			if !fr.fin {
				continue
			}
			if messageType == TextMessage && !utf8.Valid(buffer) {
				c.fail(CloseInvalidFramePayloadData, "invalid UTF-8")
				return 0, nil, ErrInvalidText
			}
			return messageType, buffer, nil

		case pingFrame:
			if err := c.writeControl(pongFrame, fr.payload); err != nil {
				c.abort()
				return 0, nil, err
			}

		case pongFrame:
			// Pong frames are informational and need no response.

		case closeFrame:
			return 0, nil, c.handleClose(fr.payload)
		}
	}
}

// WriteMessage writes a text or binary message as a single frame.
func (c *Conn) WriteMessage(messageType MessageType, data []byte) error {
	if c == nil {
		return ErrClosed
	}
	var opcode byte
	switch messageType {
	case TextMessage:
		if !utf8.Valid(data) {
			return ErrInvalidText
		}
		opcode = textFrame
	case BinaryMessage:
		opcode = binaryFrame
	default:
		return ErrInvalidMessageType
	}

	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed {
		return ErrClosed
	}
	if err := c.writeFrameLocked(opcode, data); err != nil {
		c.closed = true
		c.closeConn()
		return err
	}
	return nil
}

// WriteText writes a UTF-8 text message.
func (c *Conn) WriteText(text string) error {
	return c.WriteMessage(TextMessage, []byte(text))
}

// WriteBinary writes a binary message.
func (c *Conn) WriteBinary(data []byte) error {
	return c.WriteMessage(BinaryMessage, data)
}

// WritePing sends a ping control frame. pong replies are handled by
// ReadMessage.
func (c *Conn) WritePing(data []byte) error {
	return c.writeControl(pingFrame, data)
}

// WritePong sends a pong control frame.
func (c *Conn) WritePong(data []byte) error {
	return c.writeControl(pongFrame, data)
}

// Close sends a normal close frame and closes the connection. It is
// idempotent.
func (c *Conn) Close() error {
	return c.CloseWithCode(CloseNormalClosure, "")
}

// CloseWithCode sends a close frame with code and text, then closes the
// connection. The reason may be at most 123 bytes.
func (c *Conn) CloseWithCode(code int, text string) error {
	if c == nil {
		return ErrClosed
	}
	payload, err := closePayload(code, text)
	if err != nil {
		c.closeConn()
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	writeErr := c.writeFrameLocked(closeFrame, payload)
	c.closeConn()
	return writeErr
}

func (c *Conn) writeControl(opcode byte, payload []byte) error {
	if len(payload) > 125 {
		return ErrControlTooLarge
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed {
		return ErrClosed
	}
	if err := c.writeFrameLocked(opcode, payload); err != nil {
		c.closed = true
		c.closeConn()
		return err
	}
	return nil
}

func (c *Conn) handleClose(payload []byte) error {
	if len(payload) == 1 {
		c.fail(CloseProtocolError, "invalid close payload")
		return ErrProtocol
	}
	code := CloseNoStatusReceived
	text := ""
	if len(payload) >= 2 {
		code = int(binary.BigEndian.Uint16(payload[:2]))
		text = string(payload[2:])
		if !validCloseCode(code) {
			c.fail(CloseProtocolError, "invalid close code")
			return ErrProtocol
		}
		if !utf8.ValidString(text) {
			c.fail(CloseInvalidFramePayloadData, "invalid close reason")
			return ErrInvalidText
		}
	}

	c.writeMu.Lock()
	if !c.closed {
		c.closed = true
		var echo []byte
		if code != CloseNoStatusReceived {
			echo, _ = closePayload(code, "")
		}
		_ = c.writeFrameLocked(closeFrame, echo)
	}
	c.writeMu.Unlock()
	c.closeConn()
	return &CloseError{Code: code, Text: text}
}

func (c *Conn) fail(code int, text string) {
	if c == nil {
		return
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	payload, err := closePayload(code, text)
	if err == nil {
		_ = c.writeFrameLocked(closeFrame, payload)
	}
	c.closeConn()
}

func (c *Conn) abort() {
	if c == nil {
		return
	}
	c.closeConn()
	c.writeMu.Lock()
	c.closed = true
	c.writeMu.Unlock()
}

func (c *Conn) closeConn() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

func (u *Upgrader) checkOrigin(r *http.Request) bool {
	if u.CheckOrigin != nil {
		return u.CheckOrigin(r)
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	return strings.EqualFold(parsed.Host, r.Host)
}

func (u *Upgrader) selectSubprotocol(values []string) string {
	if len(u.Subprotocols) == 0 {
		return ""
	}
	supported := make(map[string]bool, len(u.Subprotocols))
	for _, protocol := range u.Subprotocols {
		supported[protocol] = true
	}
	for _, value := range values {
		for _, protocol := range strings.Split(value, ",") {
			protocol = strings.TrimSpace(protocol)
			if supported[protocol] {
				return protocol
			}
		}
	}
	return ""
}

func headerHasToken(header http.Header, name, token string) bool {
	for _, value := range header.Values(name) {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

func validWebSocketKey(key string) bool {
	decoded, err := base64.StdEncoding.DecodeString(key)
	return err == nil && len(decoded) == 16
}

func acceptKey(key string) string {
	sum := sha1.Sum([]byte(key + websocketGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}
