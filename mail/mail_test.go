package mail

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

func TestBuildPlain(t *testing.T) {
	payload, err := Build(Message{
		From:    "Ada <ada@example.com>",
		To:      []string{"Bob <bob@example.com>"},
		Subject: "Merhaba dünya",
		Text:    "satır & değer",
		Headers: map[string]string{"X-Trace": "abc"},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	message, err := netmail.ReadMessage(bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	from, err := netmail.ParseAddress(message.Header.Get("From"))
	if err != nil || from.Address != "ada@example.com" || from.Name != "Ada" {
		t.Errorf("From = %#v, %v", from, err)
	}
	to, err := netmail.ParseAddress(message.Header.Get("To"))
	if err != nil || to.Address != "bob@example.com" || to.Name != "Bob" {
		t.Errorf("To = %#v, %v", to, err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil || subject != "Merhaba dünya" {
		t.Errorf("Subject = %q, %v", subject, err)
	}
	if got := message.Header.Get("X-Trace"); got != "abc" {
		t.Errorf("X-Trace = %q", got)
	}
	if message.Header.Get("Date") == "" || message.Header.Get("MIME-Version") != "1.0" {
		t.Errorf("missing standard headers: %#v", message.Header)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if string(body) != "satır & değer" {
		t.Errorf("body = %q", body)
	}
	if strings.Contains(string(payload), "Bcc:") {
		t.Errorf("message leaks Bcc header:\n%s", payload)
	}
}

func TestBuildAlternative(t *testing.T) {
	payload, err := Build(Message{
		From: "ada@example.com",
		To:   []string{"bob@example.com"},
		Text: "düz metin",
		HTML: "<p>html</p>",
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	message, err := netmail.ReadMessage(bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("Content-Type = %q, %v", message.Header.Get("Content-Type"), err)
	}
	reader := multipart.NewReader(message.Body, params["boundary"])
	var types []string
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("NextPart: %v", err)
		}
		partType, _, err := mime.ParseMediaType(part.Header.Get("Content-Type"))
		if err != nil {
			t.Fatal(err)
		}
		types = append(types, partType)
		body, err := io.ReadAll(quotedprintable.NewReader(part))
		if err != nil {
			t.Fatal(err)
		}
		switch partType {
		case "text/plain":
			if string(body) != "düz metin" {
				t.Errorf("text part = %q", body)
			}
		case "text/html":
			if string(body) != "<p>html</p>" {
				t.Errorf("html part = %q", body)
			}
		default:
			t.Errorf("unexpected part type %q", partType)
		}
	}
	if got := strings.Join(types, ","); got != "text/plain,text/html" {
		t.Errorf("parts = %q", got)
	}
}

func TestBuildValidation(t *testing.T) {
	valid := Message{From: "ada@example.com", To: []string{"bob@example.com"}}
	cases := []struct {
		name   string
		change func(*Message)
		want   error
	}{
		{name: "no from", change: func(m *Message) { m.From = "" }, want: ErrInvalidAddress},
		{name: "bad from", change: func(m *Message) { m.From = "ada" }, want: ErrInvalidAddress},
		{name: "bad to", change: func(m *Message) { m.To = []string{"bob@example.com\r\nBcc: eve@example.com"} }, want: ErrInvalidAddress},
		{name: "no recipient", change: func(m *Message) { m.To = nil }, want: ErrEmptyRecipient},
		{name: "subject break", change: func(m *Message) { m.Subject = "one\r\ntwo" }, want: ErrInvalidHeader},
		{name: "reserved header", change: func(m *Message) { m.Headers = map[string]string{"Bcc": "eve@example.com"} }, want: ErrInvalidHeader},
		{name: "header name", change: func(m *Message) { m.Headers = map[string]string{"Bad Header": "x"} }, want: ErrInvalidHeader},
		{name: "header value", change: func(m *Message) { m.Headers = map[string]string{"X-Test": "a\r\nb"} }, want: ErrInvalidHeader},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			message := valid
			message.To = append([]string(nil), valid.To...)
			test.change(&message)
			_, err := Build(message)
			if !errors.Is(err, test.want) {
				t.Fatalf("Build error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestEnvelope(t *testing.T) {
	from, recipients, err := Envelope(Message{
		From: "Ada <ada@example.com>",
		To:   []string{"bob@example.com", "BOB@example.com"},
		Cc:   []string{"carol@example.com"},
		Bcc:  []string{"bob@example.com"},
	})
	if err != nil {
		t.Fatalf("Envelope: %v", err)
	}
	if from != "ada@example.com" {
		t.Errorf("from = %q", from)
	}
	if got := strings.Join(recipients, ","); got != "bob@example.com,carol@example.com" {
		t.Errorf("recipients = %q", got)
	}
	if _, _, err := Envelope(Message{From: "ada@example.com"}); !errors.Is(err, ErrEmptyRecipient) {
		t.Errorf("empty envelope = %v", err)
	}
}

func TestMemoryMailer(t *testing.T) {
	ctx := context.Background()
	mailer := NewMemoryMailer()
	message := Message{
		From:    "ada@example.com",
		To:      []string{"bob@example.com"},
		Subject: "selam",
		Text:    "gövde",
		Headers: map[string]string{"X-Test": "one"},
	}
	if err := mailer.Send(ctx, message); err != nil {
		t.Fatalf("Send: %v", err)
	}
	message.To[0] = "changed@example.com"
	message.Headers["X-Test"] = "changed"

	messages := mailer.Messages()
	if len(messages) != 1 || messages[0].To[0] != "bob@example.com" || messages[0].Headers["X-Test"] != "one" {
		t.Fatalf("Messages = %#v", messages)
	}
	messages[0].To[0] = "mutated@example.com"
	messages[0].Headers["X-Test"] = "mutated"
	again := mailer.Messages()
	if again[0].To[0] != "bob@example.com" || again[0].Headers["X-Test"] != "one" {
		t.Fatalf("stored message mutated: %#v", again)
	}

	if err := mailer.Send(nil, message); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := mailer.Send(canceled, message); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled = %v", err)
	}
	if err := mailer.Send(ctx, Message{}); !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("invalid = %v", err)
	}
	mailer.Clear()
	if len(mailer.Messages()) != 0 {
		t.Fatal("Clear did not remove messages")
	}
	mailer.Clear()
}

func TestSMTPMailer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	type result struct {
		payload    []byte
		recipients []string
		err        error
	}
	results := make(chan result, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			results <- result{err: err}
			return
		}
		defer connection.Close()
		_ = connection.SetDeadline(time.Now().Add(5 * time.Second))
		reader := textproto.NewReader(bufio.NewReader(connection))
		writer := bufio.NewWriter(connection)
		writeLine := func(line string) error {
			if _, err := writer.WriteString(line + "\r\n"); err != nil {
				return err
			}
			return writer.Flush()
		}
		if err := writeLine("220 fake SMTP"); err != nil {
			results <- result{err: err}
			return
		}

		var (
			recipients []string
			dataSeen   bool
		)
		for {
			line, err := reader.ReadLine()
			if err != nil {
				results <- result{err: err}
				return
			}
			upper := strings.ToUpper(line)
			switch {
			case strings.HasPrefix(upper, "EHLO"):
				if err := writeLine("250-fake"); err != nil {
					results <- result{err: err}
					return
				}
				if err := writeLine("250-8BITMIME"); err != nil {
					results <- result{err: err}
					return
				}
				if err := writeLine("250 OK"); err != nil {
					results <- result{err: err}
					return
				}
			case strings.HasPrefix(upper, "MAIL FROM:"):
				if err := writeLine("250 OK"); err != nil {
					results <- result{err: err}
					return
				}
			case strings.HasPrefix(upper, "RCPT TO:"):
				address := strings.TrimSpace(line[len("RCPT TO:"):])
				address = strings.TrimSuffix(strings.TrimPrefix(address, "<"), ">")
				recipients = append(recipients, address)
				if err := writeLine("250 OK"); err != nil {
					results <- result{err: err}
					return
				}
			case strings.HasPrefix(upper, "DATA"):
				if err := writeLine("354 send data"); err != nil {
					results <- result{err: err}
					return
				}
				payload, err := reader.ReadDotBytes()
				if err != nil {
					results <- result{err: err}
					return
				}
				if err := writeLine("250 queued"); err != nil {
					results <- result{err: err}
					return
				}
				dataSeen = true
				results <- result{payload: payload, recipients: recipients}
			case strings.HasPrefix(upper, "QUIT"):
				_ = writeLine("221 bye")
				if !dataSeen {
					results <- result{err: errors.New("unexpected QUIT before DATA")}
				}
				return
			default:
				if err := writeLine("250 OK"); err != nil {
					results <- result{err: err}
					return
				}
			}
		}
	}()

	mailer, err := NewSMTPMailer(listener.Addr().String(), "localhost", WithSMTPTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("NewSMTPMailer: %v", err)
	}
	err = mailer.Send(context.Background(), Message{
		From:    "ada@example.com",
		To:      []string{"bob@example.com"},
		Cc:      []string{"carol@example.com"},
		Bcc:     []string{"bob@example.com"},
		Subject: "SMTP testi",
		Text:    "merhaba",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	got := <-results
	if got.err != nil {
		t.Fatalf("server: %v", got.err)
	}
	if strings.Join(got.recipients, ",") != "bob@example.com,carol@example.com" {
		t.Errorf("recipients = %#v", got.recipients)
	}
	message, err := netmail.ReadMessage(bytes.NewReader(got.payload))
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}
	if message.Header.Get("Bcc") != "" {
		t.Errorf("Bcc leaked: %#v", message.Header)
	}
	subject, _ := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if subject != "SMTP testi" {
		t.Errorf("Subject = %q", subject)
	}
}

func TestSMTPMailerValidation(t *testing.T) {
	if _, err := NewSMTPMailer("", "localhost"); err == nil {
		t.Error("empty address accepted")
	}
	if _, err := NewSMTPMailer("127.0.0.1:1", ""); err == nil {
		t.Error("empty host accepted")
	}
	mailer, err := NewSMTPMailer("127.0.0.1:1", "localhost", WithSMTPTimeout(-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := mailer.Send(canceled, Message{From: "ada@example.com", To: []string{"bob@example.com"}}); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled Send = %v", err)
	}
	if err := mailer.Send(context.Background(), Message{}); !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("invalid Send = %v", err)
	}
	var nilMailer *SMTPMailer
	if err := nilMailer.Send(context.Background(), Message{}); !errors.Is(err, ErrNilMailer) {
		t.Errorf("nil Send = %v", err)
	}
	var nilMemory *MemoryMailer
	if err := nilMemory.Send(context.Background(), Message{}); !errors.Is(err, ErrNilMailer) {
		t.Errorf("nil memory Send = %v", err)
	}
}
