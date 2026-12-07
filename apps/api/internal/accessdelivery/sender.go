package accessdelivery

import (
	"context"
	"fmt"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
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
		if s.Email.Address == "" || s.Email.From == "" {
			return fmt.Errorf("email channel is not configured")
		}
		auth := smtp.Auth(nil)
		if s.Email.User != "" {
			auth = smtp.PlainAuth("", s.Email.User, s.Email.Password, strings.Split(s.Email.Address, ":")[0])
		}
		body := "Subject: Dein Zugang zu Nahbar\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nLege dein Passwort fest: " + message.Link
		return smtp.SendMail(s.Email.Address, auth, s.Email.From, []string{message.To}, []byte(body))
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
