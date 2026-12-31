# Faraz SMS

Send SMS notifications using the official [Faraz SMS](https://farazsms.com) REST API ([API documentation](https://docs.farazsms.com)).

## Parameters

The Faraz SMS notification service supports the following configuration parameters:

* `apiKey` - (Required) Your Faraz SMS Web Service API key (sent in the `Api-Key` request header).
* `lineNumber` - (Required) Sender line number configured in your Faraz SMS panel (e.g. `3000505`).
* `apiUrl` - (Optional) Base API URL. Defaults to `https://api.farazsms.com`.
* `numberFormat` - (Optional) Digit format for simple SMS (`english` or `persian`). Defaults to `english`.
* `insecureSkipVerify` - (Optional) Skip TLS certificate verification. Defaults to `false`.

## Configuration

1. Obtain an API key from your Faraz SMS panel and store it in `argocd-notifications-secret`.
2. Configure the `farazsms` service in `argocd-notifications-cm`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: argocd-notifications-cm
data:
  service.farazsms: |
    apiKey: $farazsms-api-key
    lineNumber: "3000505"
```

3. Subscribe to notifications by specifying one or more comma-separated recipient phone numbers:

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  annotations:
    notifications.argoproj.io/subscribe.on-sync-failed.farazsms: "+989120000000"
```

## Pattern SMS Template (Optional)

You can also send pattern-based SMS messages via `POST /ws/v1/sms/pattern`:

```yaml
  template.app-degraded-sms: |
    farazsms:
      patternCode: "your-pattern-code"
      attributes:
        app: "{{.app.metadata.name}}"
        status: "{{.app.status.health.status}}"
```
