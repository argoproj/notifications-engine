package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	texttemplate "text/template"

	"gomodules.xyz/notify"
	"gomodules.xyz/notify/smtp"

	"github.com/argoproj/notifications-engine/pkg/util/text"
)

type EmailNotification struct {
	Subject string `json:"subject,omitempty"`
	Body    string `json:"body,omitempty"`
}

func (n *EmailNotification) GetTemplater(name string, f texttemplate.FuncMap) (Templater, error) {
	subject, err := texttemplate.New(name).Funcs(f).Parse(n.Subject)
	if err != nil {
		return nil, err
	}
	body, err := texttemplate.New(name).Funcs(f).Parse(n.Body)
	if err != nil {
		return nil, err
	}

	return func(notification *Notification, vars map[string]any) error {
		if notification.Email == nil {
			notification.Email = &EmailNotification{}
		}
		var emailSubjectData bytes.Buffer
		if err := subject.Execute(&emailSubjectData, vars); err != nil {
			return err
		}

		if val := emailSubjectData.String(); val != "" {
			notification.Email.Subject = val
		}

		var emailBodyData bytes.Buffer
		if err := body.Execute(&emailBodyData, vars); err != nil {
			return err
		}
		if val := emailBodyData.String(); val != "" {
			notification.Email.Body = val
		}

		return nil
	}, nil
}

type EmailOptions struct {
	Host               string `json:"host"`
	Port               int    `json:"port"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify"`
	Username           string `json:"username"`
	Password           string `json:"password"`
	From               string `json:"from"`
	Html               bool   `json:"html"`
}

// UnmarshalJSON accepts the port as a number or as a string. A port that comes from
// the notifications Secret (port: $email-port) is always rendered as a string.
func (o *EmailOptions) UnmarshalJSON(data []byte) error {
	type plain EmailOptions
	aux := struct {
		*plain
		Port json.RawMessage `json:"port"`
	}{plain: (*plain)(o)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	raw := bytes.TrimSpace(aux.Port)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	value := string(raw)
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &value); err != nil {
			return err
		}
	}
	port, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fmt.Errorf("invalid email port %s: must be an integer", raw)
	}
	o.Port = port
	return nil
}

type emailService struct {
	client notify.ByEmail
	html   bool
}

func NewEmailService(opts EmailOptions) *emailService {
	return &emailService{
		client: smtp.New(smtp.Options{
			From:               opts.From,
			Host:               opts.Host,
			Port:               opts.Port,
			InsecureSkipVerify: opts.InsecureSkipVerify,
			Password:           opts.Password,
			Username:           opts.Username,
		}),
		html: opts.Html,
	}
}

func (s *emailService) Send(notification Notification, dest Destination) error {
	subject := ""
	body := notification.Message
	to := s.parseTo(dest.Recipient)
	if notification.Email != nil {
		subject = notification.Email.Subject
		body = text.Coalesce(notification.Email.Body, body)
	}

	email := s.client.WithSubject(subject).WithBody(body).To(to[0], to[1:]...)

	if s.html {
		return email.SendHtml()
	} else {
		return email.Send()
	}
}

func (s *emailService) parseTo(recipient string) []string {
	to := strings.Split(recipient, ",")
	for i, email := range to {
		to[i] = strings.Trim(email, " ")
	}
	return to
}
