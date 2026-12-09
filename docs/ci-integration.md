# CI Integration

Run `k8s-validate` on every pull request touching Kubernetes manifests:

```yaml
- name: Validate manifests
  run: go run ./cmd/k8s-validate -format text deploy/*.yaml
```

Use `-disable K8S005` when validating cluster-scoped manifest directories.
