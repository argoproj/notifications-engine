# Nats

## Parameters

This notification service is capable of sending simple messages via Nats.

* `url` - Nats server URL, e.g. `nats://nats:4222`
* `headers` - optional, additional headers to be sent with the message
* `username` - optional, Nats user for authentication, used only when `password` is also set
* `password` - optional, Nats password for authentication, used only when `username` is also set
* `nkey` - optional, the NKey seed (the private key that starts with `SU`) for NKey authentication. Do not use the public key here: the service signs the server nonce with the seed.

The subscription recipient is the subject the message is published to.

## Example

Resource Annotation:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx-deployment
  annotations:
    notifications.argoproj.io/subscribe.on-deployment-ready.nats: "mytopic"
```

* ConfigMap
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: argocd-notifications-cm
data:
  service.nats: |
    url: "nats://nats:4222"
    headers:
      my-header: "my-value"

  template.deployment-ready: |
    message: |
      Deployment {{.obj.metadata.name}} is ready!

  trigger.on-deployment-ready: |
    - when: any(obj.status.conditions, {.type == 'Available' && .status == 'True'})
      oncePer: obj.metadata.generation
      send: [deployment-ready]

```
