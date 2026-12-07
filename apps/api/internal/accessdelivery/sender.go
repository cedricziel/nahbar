package accessdelivery

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

type Channel string

const (
	Email Channel = "email"
	SMS   Channel = "sms"
)

type Message struct {
	To   string
	Link string
}

type Sender interface {
	Send(context.Context, Channel, Message) error
}

type SMTPConfig struct {
	Address  string
	User     string
	Password string
	From     string
}

type HTTPConfig struct {
	Endpoint string
	Token    string
	From     string
}

type MultiSender struct {
	Email  SMTPConfig
	SMS    HTTPConfig
	Client *http.Client
}

func (s MultiSender) Send(ctx context.Context, channel Channel, message Message) error {
	switch channel {
	case Email:
		return s.Email.send(ctx, message)
	case SMS:
		if s.SMS.Endpoint == "" {
			return fmt.Errorf("sms channel is not configured")
		}
		form := url.Values{"to": {message.To}, "from": {s.SMS.From}, "text": {"Lege dein Nahbar-Passwort fest: " + message.Link}}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.SMS.Endpoint, strings.NewReader(form.Encode()))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if s.SMS.Token != "" {
			req.Header.Set("Authorization", "Bearer "+s.SMS.Token)
		}
		client := s.Client
		if client == nil {
			client = http.DefaultClient
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("sms gateway returned %d", resp.StatusCode)
		}
		return nil
	default:
		return fmt.Errorf("unsupported delivery channel")
	}
}

func (s SMTPConfig) send(ctx context.Context, message Message) error {
	if s.Address == "" || s.From == "" {
		return fmt.Errorf("email channel is not configured")
	}
	host, _, err := net.SplitHostPort(s.Address)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.Address)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	} else if host != "localhost" && !net.ParseIP(host).IsLoopback() {
		return fmt.Errorf("SMTP server does not offer STARTTLS")
	}
	if s.User != "" {
		if err := client.Auth(smtp.PlainAuth("", s.User, s.Password, host)); err != nil {
			return err
		}
	}
	if err := client.Mail(s.From); err != nil {
		return err
	}
	if err := client.Rcpt(message.To); err != nil {
		return err
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	from := (&mail.Address{Address: s.From}).String()
	to := (&mail.Address{Address: message.To}).String()
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nDate: %s\r\nSubject: Dein Zugang zu Nahbar\r\n"+
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nLege dein Passwort fest: %s\r\n",
		from, to, time.Now().Format(time.RFC1123Z), message.Link)
	if _, err := data.Write([]byte(body)); err != nil {
		return err
	}
	return data.Close()
}
