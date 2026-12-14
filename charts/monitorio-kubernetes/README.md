# Monitor.io Kubernetes Agent Helm Chart

This Helm chart deploys the Monitor.io Kubernetes agent, which automatically monitors your Kubernetes CronJobs in Monitor.io.

## Installation

```bash
helm repo add monitorio https://monitor-io.github.io/monitorio-kubernetes/

helm install monitorio-agent monitorio/monitorio-kubernetes \
  --namespace monitorio --create-namespace \
  --set credentials.createSecret.apiKey=YOUR_API_KEY
```

## Values

| Parameter | Description | Default |
|-----------|-------------|---------|
| `image` | Full image override (useful for testing) | `""` |
| `repository` | Docker image repository | `ghcr.io/monitor-io/monitorio-kubernetes` |
| `imageTag` | Docker image tag | Chart's `appVersion` |
| `imagePullPolicy` | Image pull policy | `Always` |
| `imagePullSecrets` | Image pull secrets | `[]` |
| `nameOverride` | Override chart name | `""` |
| `fullnameOverride` | Override full name | `""` |

### Credentials

| Parameter | Description | Default |
|-----------|-------------|---------|
| `credentials.createSecret.apiKey` | API key (creates Secret automatically) | `""` |
| `credentials.secretName` | Name of existing Secret | `null` |
| `credentials.secretKey` | Key in existing Secret | `null` |

### Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `config.default` | Default behavior for CronJobs (`include` or `exclude`) | `include` |
| `config.defaultEnvironment` | Default Monitor.io environment name | `""` |
| `config.tags` | Tags to add to all monitors | `""` |
| `config.shipLogs` | Ship job logs to Monitor.io | `true` |
| `config.sentryEnabled` | Enable Sentry telemetry | `true` |
| `config.yourEmail` | Your email for Monitor.io support | `""` |
| `config.logLevel` | Agent log level (DEBUG, INFO, WARN, ERROR) | `""` |
| `config.logFormat` | Agent log output format (text, json) | `""` |
| `config.podFilter` | Regex to filter pods by name | `""` |
| `config.hostnameOverride` | Override Monitor.io API hostname (for testing) | `""` |

### RBAC

| Parameter | Description | Default |
|-----------|-------------|---------|
| `rbac.create` | Create RBAC resources | `true` |
| `rbac.clusterScope` | RBAC scope (`cluster` or `namespace`) | `cluster` |

### Service Account

| Parameter | Description | Default |
|-----------|-------------|---------|
| `serviceAccount.create` | Create service account | `true` |
| `serviceAccount.name` | Service account name | `""` (auto-generated) |

### Pod Settings

| Parameter | Description | Default |
|-----------|-------------|---------|
| `podSecurityContext` | Pod security context | `{}` |
| `securityContext` | Container security context | `{}` |
| `resources` | CPU/memory resources | `{}` |
| `nodeSelector` | Node selector | `{}` |
| `tolerations` | Tolerations | `[]` |
| `affinity` | Affinity rules | `{}` |

## CronJob Annotations

See the [main README](../../README.md#cronjob-annotations) for a full list of supported CronJob annotations.
