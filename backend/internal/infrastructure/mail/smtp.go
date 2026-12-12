// Package mail sends email over SMTP.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/infrastructure/config"
)

// timeout bounds one whole delivery, so that a dead server cannot hold a request.
const timeout = 10 * time.Second

// implicitTLSPort is the port whose connections are encrypted from the first byte.
const implicitTLSPort = 465

// SMTP sends plain text email. It upgrades to TLS when the server offers it, and never
// sends credentials over an unencrypted connection to another host.
type SMTP struct {
	config config.SMTP
}

// NewSMTP returns a mailer for the configured server.
func NewSMTP(cfg config.SMTP) *SMTP {
	return &SMTP{config: cfg}
}

// Send delivers one message. Its errors never quote the recipient or the body.
func (s *SMTP) Send(ctx context.Context, to, subject, body string) error {
	from, err := mail.ParseAddress(s.config.From)
	if err != nil {
		return errors.New("smtp: the sender is not an email address")
	}
	message, err := compose(from, to, subject, body)
	if err != nil {
		return fmt.Errorf("smtp: compose: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(s.config.Host, strconv.Itoa(s.config.Port)))
	if err != nil {
		return fmt.Errorf("smtp: connect: %w", err)
	}
	defer func() { _ = conn.Close() }()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("smtp: connect: %w", err)
	}

	tlsConfig := &tls.Config{ServerName: s.config.Host, MinVersion: tls.VersionTLS12}
	if s.config.Port == implicitTLSPort {
		conn = tls.Client(conn, tlsConfig)
	}
	client, err := smtp.NewClient(conn, s.config.Host)
	if err != nil {
		return failure("greeting", err)
	}
	if ok, _ := client.Extension("STARTTLS"); ok && s.config.Port != implicitTLSPort {
		if err := client.StartTLS(tlsConfig); err != nil {
			return failure("starttls", err)
		}
	}
	if s.config.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)); err != nil {
			return failure("auth", err)
		}
	}
	if err := client.Mail(from.Address); err != nil {
		return failure("sender", err)
	}
	if err := client.Rcpt(to); err != nil {
		return failure("recipient", err)
	}
	writer, err := client.Data()
	if err != nil {
		return failure("data", err)
	}
	if _, err := writer.Write(message); err != nil {
		return failure("data", err)
	}
	if err := writer.Close(); err != nil {
		return failure("data", err)
	}
	// The message is accepted by now: a failed goodbye does not undo that.
	_ = client.Quit()
	return nil
}

// failure keeps only the reply code of a server error: its text may quote the address.
func failure(step string, err error) error {
	var reply *textproto.Error
	if errors.As(err, &reply) {
		return fmt.Errorf("smtp: %s: server replied %d", step, reply.Code)
	}
	return fmt.Errorf("smtp: %s: %w", step, err)
}

// compose builds a UTF-8 message. Its callers pass a validated address as to.
func compose(from *mail.Address, to, subject, body string) ([]byte, error) {
	var message bytes.Buffer
	for _, header := range [][2]string{
		{"From", from.String()},
		{"To", (&mail.Address{Address: to}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", subject)},
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		fmt.Fprintf(&message, "%s: %s\r\n", header[0], header[1])
	}
	message.WriteString("\r\n")
	encoder := quotedprintable.NewWriter(&message)
	if _, err := encoder.Write([]byte(body)); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return message.Bytes(), nil
}
