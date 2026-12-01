package manifest

import (
	"strings"
	"testing"
)

func TestParseMultiDoc(t *testing.T) {
	yaml := `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
  namespace: prod
  labels:
    app: web
spec:
  template:
    spec:
      containers:
        - name: app
          image: ghcr.io/org/web:1.2.0
          resources:
            limits:
              cpu: "500m"
          readinessProbe:
            httpGet:
              path: /ready
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: web-cfg
  namespace: prod
`
	docs, err := Parse("test.yaml", strings.NewReader(yaml))
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if len(docs) != 2 {
		t.Fatalf("got %d docs, want 2", len(docs))
	}
	d := docs[0]
	if d.Kind != "Deployment" || d.Name != "web" || d.Namespace != "prod" {
		t.Fatalf("unexpected deployment metadata: %+v", d)
	}
	if len(d.Containers) != 1 || !d.Containers[0].HasLimits || !d.Containers[0].HasReadinessProbe {
		t.Fatalf("unexpected containers: %+v", d.Containers)
	}
}
