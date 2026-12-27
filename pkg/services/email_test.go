package services

import (
	"testing"
	"text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gomodules.xyz/notify"
	"k8s.io/utils/strings/slices"
	"sigs.k8s.io/yaml"
)

func TestGetTemplater_Email(t *testing.T) {
	n := Notification{
		Email: &EmailNotification{
			Subject: "{{.foo}}", Body: "{{.bar}}",
		},
	}

	templater, err := n.GetTemplater("", template.FuncMap{})
	require.NoError(t, err)

	var notification Notification

	err = templater(&notification, map[string]any{
		"foo": "hello",
		"bar": "world",
	})

	require.NoError(t, err)

	assert.Equal(t, "hello", notification.Email.Subject)
	assert.Equal(t, "world", notification.Email.Body)
}

type mockClient struct {
	notify.ByEmail
}

func (c *mockClient) Send() error {
	return nil
}

func (c *mockClient) SendHtml() error {
	return nil
}

func (c *mockClient) WithSubject(string) notify.ByEmail {
	return c
}

func (c *mockClient) WithBody(string) notify.ByEmail {
	return c
}

func (c *mockClient) To(string, ...string) notify.ByEmail {
	return c
}

func TestSend_SingleRecipient(t *testing.T) {
	es := emailService{&mockClient{}, false}
	err := es.Send(Notification{}, Destination{Recipient: "test@email.com"})
	if err != nil {
		t.Error("Error while sending email")
	}
}

func TestSend_MultipleRecipient(t *testing.T) {
	es := emailService{&mockClient{}, true}
	// two email addresses
	err := es.Send(Notification{}, Destination{Recipient: "test1@email.com,test2@email.com"})
	if err != nil {
		t.Error("Error while sending email")
	}
	// three email addresses
	err = es.Send(Notification{}, Destination{Recipient: "test1@email.com,test2@email.com,test3@email.com"})
	if err != nil {
		t.Error("Error while sending email")
	}
}

func TestNewEmailService(t *testing.T) {
	es := NewEmailService(EmailOptions{Html: true})
	if !es.html {
		t.Error("Html set incorrectly")
	}
}

func TestParseTo(t *testing.T) {
	es := emailService{}
	testCases := []struct {
		recipient string
		want      []string
	}{
		{"email1@email.com", []string{"email1@email.com"}},
		{" email1@email.com ", []string{"email1@email.com"}},
		{" email1@email.com  , email2@email.com,email3@email.com", []string{"email1@email.com", "email2@email.com", "email3@email.com"}},
	}
	for _, testCase := range testCases {
		got := es.parseTo(testCase.recipient)
		if !slices.Equal(testCase.want, got) {
			t.Errorf("Failed to parse \"%v\", got: %v", testCase.recipient, got)
		}
	}
}

func TestEmailOptions_Unmarshal(t *testing.T) {
	data := `
host: smtp.example.com
port: "587"
username: user
password: secret
from: argo@example.com
html: true
insecure_skip_verify: true
`
	var opts EmailOptions
	require.NoError(t, yaml.Unmarshal([]byte(data), &opts))
	assert.Equal(t, EmailOptions{
		Host:               "smtp.example.com",
		Port:               587,
		InsecureSkipVerify: true,
		Username:           "user",
		Password:           "secret",
		From:               "argo@example.com",
		Html:               true,
	}, opts)
}

func TestEmailOptions_UnmarshalPort(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		port    int
		wantErr string
	}{
		{name: "number", data: "port: 587\n", port: 587},
		{name: "string", data: "port: \"587\"\n", port: 587},
		{name: "string with spaces", data: "port: \" 465 \"\n", port: 465},
		{name: "missing", data: "host: smtp.example.com\n", port: 0},
		{name: "null", data: "port: null\n", port: 0},
		{name: "not a number", data: "port: smtp\n", wantErr: `invalid email port "smtp"`},
		{name: "not an integer", data: "port: 25.5\n", wantErr: "invalid email port 25.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts EmailOptions
			err := yaml.Unmarshal([]byte(tt.data), &opts)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.port, opts.Port)
		})
	}
}
