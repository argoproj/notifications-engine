package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	texttemplate "text/template"

	httputil "github.com/argoproj/notifications-engine/pkg/util/http"
)

const (
	farazSMSDefaultAPIURL       = "https://api.farazsms.com"
	farazSMSDefaultNumberFormat = "english"
	farazSMSSimpleEndpoint      = "/ws/v1/sms/simple"
	farazSMSPatternEndpoint     = "/ws/v1/sms/pattern"
)

// FarazSMSNotification holds optional Faraz SMS-specific fields for a notification template.
type FarazSMSNotification struct {
	LineNumber   string            `json:"lineNumber,omitempty"`
	NumberFormat string            `json:"numberFormat,omitempty"`
	PatternCode  string            `json:"patternCode,omitempty"`
	Attributes   map[string]string `json:"attributes,omitempty"`
}

// GetTemplater returns a Templater for FarazSMSNotification fields.
func (n *FarazSMSNotification) GetTemplater(name string, f texttemplate.FuncMap) (Templater, error) {
	lineNumberTmpl, err := texttemplate.New(name).Funcs(f).Parse(n.LineNumber)
	if err != nil {
		return nil, err
	}
	numberFormatTmpl, err := texttemplate.New(name).Funcs(f).Parse(n.NumberFormat)
	if err != nil {
		return nil, err
	}
	patternCodeTmpl, err := texttemplate.New(name).Funcs(f).Parse(n.PatternCode)
	if err != nil {
		return nil, err
	}
	attrTmpls := make(map[string]*texttemplate.Template, len(n.Attributes))
	for k, v := range n.Attributes {
		t, err := texttemplate.New(name + "." + k).Funcs(f).Parse(v)
		if err != nil {
			return nil, err
		}
		attrTmpls[k] = t
	}

	return func(notification *Notification, vars map[string]any) error {
		if notification.FarazSMS == nil {
			notification.FarazSMS = &FarazSMSNotification{}
		}
		var buf bytes.Buffer
		if err := lineNumberTmpl.Execute(&buf, vars); err != nil {
			return err
		}
		notification.FarazSMS.LineNumber = buf.String()

		buf.Reset()
		if err := numberFormatTmpl.Execute(&buf, vars); err != nil {
			return err
		}
		notification.FarazSMS.NumberFormat = buf.String()

		buf.Reset()
		if err := patternCodeTmpl.Execute(&buf, vars); err != nil {
			return err
		}
		notification.FarazSMS.PatternCode = buf.String()

		if len(attrTmpls) > 0 {
			renderedAttrs := make(map[string]string, len(attrTmpls))
			for k, t := range attrTmpls {
				buf.Reset()
				if err := t.Execute(&buf, vars); err != nil {
					return err
				}
				renderedAttrs[k] = buf.String()
			}
			notification.FarazSMS.Attributes = renderedAttrs
		}
		return nil
	}, nil
}

// FarazSMSOptions configures the Faraz SMS notification service.
// See https://docs.farazsms.com for API documentation.
type FarazSMSOptions struct {
	APIKey             string `json:"apiKey"`
	LineNumber         string `json:"lineNumber"`
	APIURL             string `json:"apiUrl,omitempty"`
	NumberFormat       string `json:"numberFormat,omitempty"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify,omitempty"`
	httputil.TransportOptions
}

type farazSMSService struct {
	opts FarazSMSOptions
}

// NewFarazSMSService creates a new Faraz SMS NotificationService.
func NewFarazSMSService(opts FarazSMSOptions) NotificationService {
	return &farazSMSService{opts: opts}
}

type farazSMSSimpleRequest struct {
	LineNumber   string   `json:"line_number"`
	Text         string   `json:"text"`
	Recipients   []string `json:"recipients"`
	NumberFormat string   `json:"number_format,omitempty"`
}

type farazSMSPatternRequest struct {
	Code       string            `json:"code"`
	Attributes map[string]string `json:"attributes"`
	Recipient  string            `json:"recipient"`
	LineNumber string            `json:"line_number"`
}

func parseFarazSMSRecipients(raw string) []string {
	parts := strings.Split(raw, ",")
	recipients := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			recipients = append(recipients, trimmed)
		}
	}
	return recipients
}

func (s *farazSMSService) Send(notification Notification, dest Destination) error {
	if strings.TrimSpace(s.opts.APIKey) == "" {
		return errors.New("farazsms: apiKey is required")
	}

	lineNumber := strings.TrimSpace(s.opts.LineNumber)
	numberFormat := strings.TrimSpace(s.opts.NumberFormat)
	patternCode := ""
	var attributes map[string]string

	if notification.FarazSMS != nil {
		if v := strings.TrimSpace(notification.FarazSMS.LineNumber); v != "" {
			lineNumber = v
		}
		if v := strings.TrimSpace(notification.FarazSMS.NumberFormat); v != "" {
			numberFormat = v
		}
		patternCode = strings.TrimSpace(notification.FarazSMS.PatternCode)
		attributes = notification.FarazSMS.Attributes
	}

	if lineNumber == "" {
		return errors.New("farazsms: lineNumber is required")
	}
	if numberFormat == "" {
		numberFormat = farazSMSDefaultNumberFormat
	}

	recipients := parseFarazSMSRecipients(dest.Recipient)
	if len(recipients) == 0 {
		return errors.New("farazsms: recipient phone number is required")
	}

	baseURL := strings.TrimRight(strings.TrimSpace(s.opts.APIURL), "/")
	if baseURL == "" {
		baseURL = farazSMSDefaultAPIURL
	}

	var endpoint string
	var payload any
	if patternCode != "" {
		if len(recipients) > 1 {
			return errors.New("farazsms: pattern SMS supports a single recipient per notification")
		}
		endpoint = baseURL + farazSMSPatternEndpoint
		if attributes == nil {
			attributes = map[string]string{}
		}
		payload = farazSMSPatternRequest{
			Code:       patternCode,
			Attributes: attributes,
			Recipient:  recipients[0],
			LineNumber: lineNumber,
		}
	} else {
		if strings.TrimSpace(notification.Message) == "" {
			return errors.New("farazsms: message text is required")
		}
		endpoint = baseURL + farazSMSSimpleEndpoint
		payload = farazSMSSimpleRequest{
			LineNumber:   lineNumber,
			Text:         notification.Message,
			Recipients:   recipients,
			NumberFormat: numberFormat,
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("farazsms: failed to marshal request payload: %w", err)
	}

	client, err := httputil.NewServiceHTTPClient(s.opts.TransportOptions, s.opts.InsecureSkipVerify, baseURL, "farazsms")
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("farazsms: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Api-Key", s.opts.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("farazsms: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("farazsms: failed to read response body: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("farazsms: request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	return nil
}
