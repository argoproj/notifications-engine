package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	texttemplate "text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFarazSMSSendSimple(t *testing.T) {
	var gotPath string
	var gotAPIKey string
	var gotContentType string
	var gotPayload farazSMSSimpleRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAPIKey = r.Header.Get("Api-Key")
		gotContentType = r.Header.Get("Content-Type")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotPayload))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"OK","code":200,"data":{"message_ids":[12345]}}`))
	}))
	defer server.Close()

	svc := NewFarazSMSService(FarazSMSOptions{
		APIKey:     "test-api-key",
		LineNumber: "3000505",
		APIURL:     server.URL,
	})

	err := svc.Send(
		Notification{Message: "Deployment production succeeded"},
		Destination{Service: "farazsms", Recipient: "+989120000000, +989120000001"},
	)
	require.NoError(t, err)
	assert.Equal(t, farazSMSSimpleEndpoint, gotPath)
	assert.Equal(t, "test-api-key", gotAPIKey)
	assert.Equal(t, "application/json", gotContentType)
	assert.Equal(t, "3000505", gotPayload.LineNumber)
	assert.Equal(t, "Deployment production succeeded", gotPayload.Text)
	assert.Equal(t, []string{"+989120000000", "+989120000001"}, gotPayload.Recipients)
	assert.Equal(t, "english", gotPayload.NumberFormat)
}

func TestFarazSMSSendPattern(t *testing.T) {
	var gotPath string
	var gotPayload farazSMSPatternRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotPayload))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"OK","code":200}`))
	}))
	defer server.Close()

	svc := NewFarazSMSService(FarazSMSOptions{
		APIKey:     "test-api-key",
		LineNumber: "3000505",
		APIURL:     server.URL,
	})

	err := svc.Send(
		Notification{
			FarazSMS: &FarazSMSNotification{
				PatternCode: "alert-pattern-01",
				Attributes:  map[string]string{"app": "api-gateway", "status": "Degraded"},
			},
		},
		Destination{Service: "farazsms", Recipient: "+989120000000"},
	)
	require.NoError(t, err)
	assert.Equal(t, farazSMSPatternEndpoint, gotPath)
	assert.Equal(t, "alert-pattern-01", gotPayload.Code)
	assert.Equal(t, "+989120000000", gotPayload.Recipient)
	assert.Equal(t, "3000505", gotPayload.LineNumber)
	assert.Equal(t, map[string]string{"app": "api-gateway", "status": "Degraded"}, gotPayload.Attributes)
}

func TestFarazSMSValidationAndHTTPError(t *testing.T) {
	t.Run("missing apiKey", func(t *testing.T) {
		svc := NewFarazSMSService(FarazSMSOptions{LineNumber: "3000505"})
		err := svc.Send(Notification{Message: "hello"}, Destination{Recipient: "+989120000000"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "apiKey")
	})

	t.Run("missing lineNumber", func(t *testing.T) {
		svc := NewFarazSMSService(FarazSMSOptions{APIKey: "k"})
		err := svc.Send(Notification{Message: "hello"}, Destination{Recipient: "+989120000000"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "lineNumber")
	})

	t.Run("missing recipient", func(t *testing.T) {
		svc := NewFarazSMSService(FarazSMSOptions{APIKey: "k", LineNumber: "3000505"})
		err := svc.Send(Notification{Message: "hello"}, Destination{Recipient: "  "})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "recipient")
	})

	t.Run("missing message for simple sms", func(t *testing.T) {
		svc := NewFarazSMSService(FarazSMSOptions{APIKey: "k", LineNumber: "3000505"})
		err := svc.Send(Notification{Message: ""}, Destination{Recipient: "+989120000000"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "message")
	})

	t.Run("http 401 error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
		}))
		defer server.Close()

		svc := NewFarazSMSService(FarazSMSOptions{
			APIKey:     "bad-key",
			LineNumber: "3000505",
			APIURL:     server.URL,
		})
		err := svc.Send(Notification{Message: "hello"}, Destination{Recipient: "+989120000000"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "status 401")
	})
}

func TestNewServiceFarazSMS(t *testing.T) {
	optsData := []byte("apiKey: secret-key\nlineNumber: '3000505'\nnumberFormat: persian\n")
	svc, err := NewService("farazsms", optsData)
	require.NoError(t, err)
	fSvc, ok := svc.(*farazSMSService)
	require.True(t, ok)
	assert.Equal(t, "secret-key", fSvc.opts.APIKey)
	assert.Equal(t, "3000505", fSvc.opts.LineNumber)
	assert.Equal(t, "persian", fSvc.opts.NumberFormat)
}

func TestGetTemplaterFarazSMS(t *testing.T) {
	n := Notification{
		FarazSMS: &FarazSMSNotification{
			LineNumber:  "{{.line}}",
			PatternCode: "pat-{{.env}}",
			Attributes: map[string]string{
				"app": "{{.app}}",
			},
		},
	}
	templater, err := n.GetTemplater("test", texttemplate.FuncMap{})
	require.NoError(t, err)

	var out Notification
	err = templater(&out, map[string]any{"line": "3000505", "env": "prod", "app": "billing"})
	require.NoError(t, err)
	require.NotNil(t, out.FarazSMS)
	assert.Equal(t, "3000505", out.FarazSMS.LineNumber)
	assert.Equal(t, "pat-prod", out.FarazSMS.PatternCode)
	assert.Equal(t, "billing", out.FarazSMS.Attributes["app"])
}
