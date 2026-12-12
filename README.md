# k8s-manifest-validator

A lightweight pure-Go linter and policy test suite for Kubernetes YAML manifests.

## Built-in Rules

- `K8S001`: disallow `:latest` or untagged container images
- `K8S002`: require CPU/memory resource limits
- `K8S003`: require readiness and liveness probes
- `K8S004`: disallow privileged containers
- `K8S005`: require explicit namespace on namespaced resources

## Quick Start

```bash
go test -v ./...
go run ./cmd/k8s-validate testdata/bad-deployment.yaml
```

## Additional Rules

- `K8S006`: recommend `app` or `app.kubernetes.io/name` label
- `K8S007`: recommend `resources.requests` on containers
