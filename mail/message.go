package mail

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"sort"
	"strings"
	"time"
)

// Message is an RFC 5322 message. To, Cc and Bcc are validated before use;
// Bcc addresses appear only in the SMTP envelope, never in headers.
type Message struct {
	From    string
	To      []string
	Cc      []string
	Bcc     []string
	Subject string
	Text    string
	HTML    string
	Headers map[string]string
}

var reservedHeaders = map[string]bool{
	"from":                      true,
	"to":                        true,
	"cc":                        true,
	"bcc":                       true,
	"subject":                   true,
	"date":                      true,
	"mime-version":              true,
	"content-type":              true,
	"content-transfer-encoding": true,
}

// Envelope returns the sender and unique recipient addresses used for SMTP.
func Envelope(message Message) (string, []string, error) {
	from, err := addressOf("From", message.From)
	if err != nil {
		return "", nil, err
	}
	recipients, err := envelopeRecipients(message)
	if err != nil {
		return "", nil, err
	}
	return from.Address, recipients, nil
}

// Build creates the complete message, including headers and body. Özel
// transport'lar bu çıktıyı olduğu gibi teslim edebilir.
func Build(message Message) ([]byte, error) {
	from, err := addressOf("From", message.From)
	if err != nil {
		return nil, err
	}
	to, err := addressList("To", message.To)
	if err != nil {
		return nil, err
	}
	cc, err := addressList("Cc", message.Cc)
	if err != nil {
		return nil, err
	}
	if _, err := envelopeRecipients(message); err != nil {
		return nil, err
	}
	headers, err := customHeaders(message.Headers)
	if err != nil {
		return nil, err
	}
	if containsLineBreak(message.Subject) {
		return nil, fmt.Errorf("%w: Subject contains a line break", ErrInvalidHeader)
	}

	var body bytes.Buffer
	body.WriteString("From: " + from.String() + "\r\n")
	if len(to) > 0 {
		body.WriteString("To: " + addressHeader(to) + "\r\n")
	}
	if len(cc) > 0 {
		body.WriteString("Cc: " + addressHeader(cc) + "\r\n")
	}
	if message.Subject != "" {
		body.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", message.Subject) + "\r\n")
	}
	body.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	body.WriteString("MIME-Version: 1.0\r\n")
	for _, header := range headers {
		body.WriteString(header.name + ": " + header.value + "\r\n")
	}

	if message.HTML != "" && message.Text != "" {
		boundary, err := randomBoundary()
		if err != nil {
			return nil, err
		}
		body.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
		writer := multipart.NewWriter(&body)
		if err := writer.SetBoundary(boundary); err != nil {
			return nil, fmt.Errorf("mail: boundary: %w", err)
		}
		if err := writeAlternative(writer, "text/plain; charset=utf-8", message.Text); err != nil {
			return nil, err
		}
		if err := writeAlternative(writer, "text/html; charset=utf-8", message.HTML); err != nil {
			return nil, err
		}
		if err := writer.Close(); err != nil {
			return nil, fmt.Errorf("mail: close multipart: %w", err)
		}
	} else {
		contentType := "text/plain; charset=utf-8"
		content := message.Text
		if message.HTML != "" {
			contentType = "text/html; charset=utf-8"
			content = message.HTML
		}
		body.WriteString("Content-Type: " + contentType + "\r\n")
		body.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writer := quotedprintable.NewWriter(&body)
		if _, err := writer.Write([]byte(content)); err != nil {
			return nil, fmt.Errorf("mail: encode body: %w", err)
		}
		if err := writer.Close(); err != nil {
			return nil, fmt.Errorf("mail: encode body: %w", err)
		}
	}
	return body.Bytes(), nil
}

func writeAlternative(writer *multipart.Writer, contentType, content string) error {
	part, err := writer.CreatePart(map[string][]string{
		"Content-Type":              {contentType},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return fmt.Errorf("mail: create part: %w", err)
	}
	encoder := quotedprintable.NewWriter(part)
	if _, err := encoder.Write([]byte(content)); err != nil {
		return fmt.Errorf("mail: encode part: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("mail: encode part: %w", err)
	}
	return nil
}

func containsLineBreak(value string) bool {
	return strings.IndexByte(value, 13) >= 0 || strings.IndexByte(value, 10) >= 0 || strings.IndexByte(value, 0) >= 0
}

func addressOf(field, value string) (*mail.Address, error) {
	if containsLineBreak(value) {
		return nil, fmt.Errorf("%w: %s contains a line break", ErrInvalidAddress, field)
	}
	if strings.TrimSpace(value) == "" {
		return nil, fmt.Errorf("%w: %s is empty", ErrInvalidAddress, field)
	}
	address, err := mail.ParseAddress(value)
	if err != nil {
		return nil, fmt.Errorf("%w: %s %q", ErrInvalidAddress, field, value)
	}
	return address, nil
}

func addressList(field string, values []string) ([]*mail.Address, error) {
	addresses := make([]*mail.Address, 0, len(values))
	for _, value := range values {
		address, err := addressOf(field, value)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
	}
	return addresses, nil
}

func envelopeRecipients(message Message) ([]string, error) {
	all := make([]string, 0, len(message.To)+len(message.Cc)+len(message.Bcc))
	for _, group := range [][]string{message.To, message.Cc, message.Bcc} {
		for _, value := range group {
			address, err := addressOf("To", value)
			if err != nil {
				return nil, err
			}
			all = append(all, address.Address)
		}
	}
	if len(all) == 0 {
		return nil, ErrEmptyRecipient
	}
	seen := make(map[string]bool, len(all))
	unique := all[:0]
	for _, address := range all {
		key := strings.ToLower(address)
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, address)
	}
	return unique, nil
}

func addressHeader(addresses []*mail.Address) string {
	values := make([]string, 0, len(addresses))
	for _, address := range addresses {
		values = append(values, address.String())
	}
	return strings.Join(values, ", ")
}

type header struct {
	name  string
	value string
}

func customHeaders(headers map[string]string) ([]header, error) {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)

	result := make([]header, 0, len(names))
	for _, name := range names {
		value := headers[name]
		if !validHeaderName(name) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidHeader, name)
		}
		if reservedHeaders[strings.ToLower(name)] {
			return nil, fmt.Errorf("%w: %q is managed by the mailer", ErrInvalidHeader, name)
		}
		if containsLineBreak(value) {
			return nil, fmt.Errorf("%w: %q contains a line break", ErrInvalidHeader, name)
		}
		result = append(result, header{name: name, value: value})
	}
	return result, nil
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		switch {
		case character >= 'a' && character <= 'z':
		case character >= 'A' && character <= 'Z':
		case character >= '0' && character <= '9':
		case character == '-':
		default:
			return false
		}
	}
	return true
}

func randomBoundary() (string, error) {
	var buffer [16]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return "", fmt.Errorf("mail: boundary: %w", err)
	}
	return "bracket-" + hex.EncodeToString(buffer[:]), nil
}
