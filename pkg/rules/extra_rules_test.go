package rules

import (
	"testing"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
)

func TestExtraRules(t *testing.T) {
	res := manifest.Resource{
		Kind:      "Deployment",
		Name:      "worker",
		Namespace: "prod",
		File:      "worker.yaml",
		Labels:    map[string]string{},
		Containers: []manifest.Container{
			{Name: "worker", Image: "ghcr.io/org/worker:1.0.0"},
		},
	}

	if got := (RequireAppLabelRule{}).Check(res); len(got) != 1 || got[0].RuleID != "K8S006" {
		t.Fatalf("expected K8S006 finding, got %+v", got)
	}
	if got := (RequireRequestsRule{}).Check(res); len(got) != 1 || got[0].RuleID != "K8S007" {
		t.Fatalf("expected K8S007 finding, got %+v", got)
	}

	res.Labels["app"] = "worker"
	res.Containers[0].HasRequests = true
	if got := (RequireAppLabelRule{}).Check(res); len(got) != 0 {
		t.Fatalf("expected no K8S006 findings, got %+v", got)
	}
	if got := (RequireRequestsRule{}).Check(res); len(got) != 0 {
		t.Fatalf("expected no K8S007 findings, got %+v", got)
	}
}
