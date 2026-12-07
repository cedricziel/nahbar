package deliverytest

import (
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

type Email struct {
	From, To, Body string
}

type SMTP struct {
	Address  string
	Messages <-chan Email
}

// ListenSMTP accepts one SMTP transaction per connection on loopback.
func ListenSMTP(t *testing.T, dataStatus int) SMTP {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	messages := make(chan Email, 8)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			readEmail(conn, messages, dataStatus)
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-done
	})
	return SMTP{Address: listener.Addr().String(), Messages: messages}
}

func readEmail(conn net.Conn, messages chan<- Email, dataStatus int) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	smtp := textproto.NewConn(conn)
	if smtp.PrintfLine("220 localhost SMTP test receiver") != nil {
		return
	}
	var message Email
	for {
		line, err := smtp.ReadLine()
		if err != nil {
			return
		}
		switch {
		case strings.HasPrefix(line, "EHLO "), strings.HasPrefix(line, "HELO "):
			err = smtp.PrintfLine("250 localhost")
		case strings.HasPrefix(line, "MAIL FROM:"):
			message.From = strings.Trim(line[len("MAIL FROM:"):], "<>")
			err = smtp.PrintfLine("250 sender accepted")
		case strings.HasPrefix(line, "RCPT TO:"):
			message.To = strings.Trim(line[len("RCPT TO:"):], "<>")
			err = smtp.PrintfLine("250 recipient accepted")
		case line == "DATA":
			if smtp.PrintfLine("354 send message") != nil {
				return
			}
			body, err := smtp.ReadDotBytes()
			if err != nil {
				return
			}
			message.Body = string(body)
			select {
			case messages <- message:
			default:
				_ = smtp.PrintfLine("452 test receiver full")
				return
			}
			_ = smtp.PrintfLine("%d test delivery result", dataStatus)
			return
		default:
			err = smtp.PrintfLine("500 unsupported command")
		}
		if err != nil {
			return
		}
	}
}
