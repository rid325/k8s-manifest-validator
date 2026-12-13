# Validation Rules

| ID | Severity | Description |
| :--- | :--- | :--- |
| `K8S001` | error | Disallow `:latest` or untagged container images |
| `K8S002` | warning | Require `resources.limits` on containers |
| `K8S003` | warning | Require `readinessProbe` and `livenessProbe` on Deployments/StatefulSets |
| `K8S004` | error | Disallow `privileged: true` containers |
| `K8S005` | warning | Require explicit `metadata.namespace` |
