# FAQ

## Why avoid `:latest` tags?

Mutable tags prevent deterministic rollbacks and can trigger different container versions across nodes.

## Does this require a live Kubernetes cluster?

No. Parsing and policy evaluation run completely offline against local YAML files.
