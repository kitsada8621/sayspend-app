package mail

import (
	"bufio"
	"context"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"testing"

	"github.com/kitsada8621/sayspend-app/internal/infrastructure/config"
)

// serve answers one SMTP conversation and returns the message it received.
func serve(t *testing.T, rcptReply string) (config.SMTP, <-chan string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	received := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		lines := bufio.NewReader(conn)
		say := func(reply string) { _, _ = io.WriteString(conn, reply+"\r\n") }
		say("220 ready")
		for {
			line, err := lines.ReadString('\n')
			if err != nil {
				return
			}
			switch command := strings.ToUpper(line); {
			case strings.HasPrefix(command, "RCPT"):
				say(rcptReply)
			case strings.HasPrefix(command, "DATA"):
				say("354 go ahead")
				var message strings.Builder
				for {
					line, err := lines.ReadString('\n')
					if err != nil || line == ".\r\n" {
						break
					}
					message.WriteString(line)
				}
				received <- message.String()
				say("250 queued")
			case strings.HasPrefix(command, "QUIT"):
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	number, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	return config.SMTP{Host: host, Port: number, From: "SaySpend <noreply@example.com>"}, received
}

func TestSendDeliversAThaiMessage(t *testing.T) {
	server, received := serve(t, "250 ok")

	err := NewSMTP(server).Send(context.Background(), "new@example.com", "คำเชิญ", "เปิดลิงก์นี้\n\nhttps://sayspend.example/set-password#abc")

	if err != nil {
		t.Fatal(err)
	}
	message, err := mail.ReadMessage(strings.NewReader(<-received))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil || subject != "คำเชิญ" || message.Header.Get("To") != "<new@example.com>" {
		t.Errorf("header = %v", message.Header)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil || !strings.Contains(string(body), "เปิดลิงก์นี้") || !strings.Contains(string(body), "#abc") {
		t.Errorf("body = %q", body)
	}
}

func TestSendErrorsDoNotQuoteTheAddress(t *testing.T) {
	server, _ := serve(t, "550 no such user new@example.com")

	err := NewSMTP(server).Send(context.Background(), "new@example.com", "subject", "body")

	if err == nil || strings.Contains(err.Error(), "new@example.com") || !strings.Contains(err.Error(), "550") {
		t.Errorf("err = %v", err)
	}
}
