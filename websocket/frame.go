package websocket

import (
	"encoding/binary"
	"io"
	"unicode/utf8"
)

const (
	continuationFrame = 0x0
	textFrame         = 0x1
	binaryFrame       = 0x2
	closeFrame        = 0x8
	pingFrame         = 0x9
	pongFrame         = 0xa
)

type frame struct {
	fin     bool
	opcode  byte
	payload []byte
}

func (c *Conn) readFrame() (frame, error) {
	var header [2]byte
	if _, err := io.ReadFull(c.reader, header[:]); err != nil {
		return frame{}, err
	}
	fin := header[0]&0x80 != 0
	if header[0]&0x70 != 0 {
		return frame{}, ErrProtocol
	}
	opcode := header[0] & 0x0f
	switch opcode {
	case continuationFrame, textFrame, binaryFrame, closeFrame, pingFrame, pongFrame:
	default:
		return frame{}, ErrProtocol
	}
	if header[1]&0x80 == 0 {
		return frame{}, ErrProtocol
	}

	length := int64(header[1] & 0x7f)
	switch length {
	case 126:
		var extended [2]byte
		if _, err := io.ReadFull(c.reader, extended[:]); err != nil {
			return frame{}, err
		}
		length = int64(binary.BigEndian.Uint16(extended[:]))
		if length < 126 {
			return frame{}, ErrProtocol
		}
	case 127:
		var extended [8]byte
		if _, err := io.ReadFull(c.reader, extended[:]); err != nil {
			return frame{}, err
		}
		value := binary.BigEndian.Uint64(extended[:])
		if value&(1<<63) != 0 {
			return frame{}, ErrProtocol
		}
		length = int64(value)
		if length < 65536 {
			return frame{}, ErrProtocol
		}
	}

	control := opcode >= closeFrame
	if control {
		if !fin || length > 125 {
			return frame{}, ErrProtocol
		}
	} else if length > c.readLimit {
		return frame{}, ErrReadLimit
	}
	if length > int64(int(^uint(0)>>1)) {
		return frame{}, ErrReadLimit
	}

	var mask [4]byte
	if _, err := io.ReadFull(c.reader, mask[:]); err != nil {
		return frame{}, err
	}
	if length == 0 {
		return frame{fin: fin, opcode: opcode}, nil
	}
	payload := make([]byte, int(length))
	if _, err := io.ReadFull(c.reader, payload); err != nil {
		return frame{}, err
	}
	for index := range payload {
		payload[index] ^= mask[index&3]
	}
	return frame{fin: fin, opcode: opcode, payload: payload}, nil
}

func (c *Conn) writeFrameLocked(opcode byte, payload []byte) error {
	if opcode >= closeFrame && len(payload) > 125 {
		return ErrControlTooLarge
	}
	var header [10]byte
	header[0] = 0x80 | opcode
	length := len(payload)
	var headerLength int
	switch {
	case length <= 125:
		header[1] = byte(length)
		headerLength = 2
	case length <= 65535:
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(length))
		headerLength = 4
	default:
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(length))
		headerLength = 10
	}
	if _, err := c.writer.Write(header[:headerLength]); err != nil {
		return err
	}
	if len(payload) > 0 {
		if _, err := c.writer.Write(payload); err != nil {
			return err
		}
	}
	return c.writer.Flush()
}

func closePayload(code int, text string) ([]byte, error) {
	if !validCloseCode(code) {
		return nil, ErrInvalidCloseCode
	}
	if !utf8.ValidString(text) {
		return nil, ErrInvalidText
	}
	if len(text) > 123 {
		return nil, ErrControlTooLarge
	}
	payload := make([]byte, 2+len(text))
	binary.BigEndian.PutUint16(payload[:2], uint16(code))
	copy(payload[2:], text)
	return payload, nil
}

func validCloseCode(code int) bool {
	switch {
	case code >= 3000 && code <= 4999:
		return true
	case code >= 1000 && code <= 1014:
		switch code {
		case 1004, 1005, 1006:
			return false
		default:
			return true
		}
	default:
		return false
	}
}
