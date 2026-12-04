package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// SMTPMailer delivers messages through net/smtp.
type SMTPMailer struct {
	Addr    string
	Host    string
	Auth    smtp.Auth
	TLS     *tls.Config
	Timeout time.Duration
}

// SMTPOption customizes an SMTPMailer.
type SMTPOption func(*SMTPMailer)

// WithSMTPAuth enables SMTP authentication.
func WithSMTPAuth(auth smtp.Auth) SMTPOption {
	return func(mailer *SMTPMailer) { mailer.Auth = auth }
}

// WithSMTPTLS enables STARTTLS with config.
func WithSMTPTLS(config *tls.Config) SMTPOption {
	return func(mailer *SMTPMailer) { mailer.TLS = config }
}

// WithSMTPTimeout sets the dial and operation timeout. Default 10s.
func WithSMTPTimeout(timeout time.Duration) SMTPOption {
	return func(mailer *SMTPMailer) { mailer.Timeout = timeout }
}

// NewSMTPMailer validates the address and EHLO host.
func NewSMTPMailer(addr, host string, options ...SMTPOption) (*SMTPMailer, error) {
	if strings.TrimSpace(addr) == "" || strings.TrimSpace(host) == "" {
		return nil, fmt.Errorf("mail: SMTP address and host are required")
	}
	mailer := &SMTPMailer{Addr: addr, Host: host, Timeout: 10 * time.Second}
	for _, option := range options {
		if option != nil {
			option(mailer)
		}
	}
	if mailer.Timeout <= 0 {
		mailer.Timeout = 10 * time.Second
	}
	return mailer, nil
}

// Send builds and delivers message.
func (m *SMTPMailer) Send(ctx context.Context, message Message) error {
	if m == nil {
		return ErrNilMailer
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	payload, err := Build(message)
	if err != nil {
		return err
	}
	from, recipients, err := Envelope(message)
	if err != nil {
		return err
	}

	dialer := &net.Dialer{Timeout: m.Timeout}
	connection, err := dialer.DialContext(ctx, "tcp", m.Addr)
	if err != nil {
		return fmt.Errorf("mail: dial %s: %w", m.Addr, err)
	}
	deadline := time.Now().Add(m.Timeout)
	if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
		deadline = contextDeadline
	}
	_ = connection.SetDeadline(deadline)
	client, err := smtp.NewClient(connection, m.Host)
	if err != nil {
		_ = connection.Close()
		return fmt.Errorf("mail: smtp: %w", err)
	}
	defer client.Close()

	if m.TLS != nil {
		config := m.TLS.Clone()
		if config.ServerName == "" {
			config.ServerName = m.Host
		}
		if err := client.StartTLS(config); err != nil {
			return fmt.Errorf("mail: starttls: %w", err)
		}
	}
	if m.Auth != nil {
		if err := client.Auth(m.Auth); err != nil {
			return fmt.Errorf("mail: auth: %w", err)
		}
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("mail: sender: %w", err)
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("mail: recipient %q: %w", recipient, err)
		}
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("mail: data: %w", err)
	}
	if _, err := writer.Write(payload); err != nil {
		_ = writer.Close()
		return fmt.Errorf("mail: write data: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("mail: close data: %w", err)
	}
	if err := client.Quit(); err != nil && !errors.Is(err, io.EOF) && !strings.Contains(err.Error(), "closed") {
		return fmt.Errorf("mail: quit: %w", err)
	}
	return nil
}

func contextError(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}
