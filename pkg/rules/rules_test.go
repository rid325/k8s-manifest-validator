package rules

import (
	"testing"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
)

func TestRunnerFindsViolations(t *testing.T) {
	res := manifest.Resource{
		Kind: "Deployment",
		Name: "api",
		File: "api.yaml",
		Containers: []manifest.Container{
			{Name: "api", Image: "nginx:latest", Privileged: true},
		},
	}
	runner := &Runner{}
	findings := runner.Evaluate([]manifest.Resource{res})
	gotIDs := map[string]int{}
	for _, f := range findings {
		gotIDs[f.RuleID]++
	}
	for _, id := range []string{"K8S001", "K8S002", "K8S003", "K8S004", "K8S005"} {
		if gotIDs[id] == 0 {
			t.Errorf("expected finding for %s, got %v", id, gotIDs)
		}
	}
}

func TestRunnerCleanDeployment(t *testing.T) {
	res := manifest.Resource{
		Kind:      "Deployment",
		Name:      "api",
		Namespace: "prod",
		File:      "api.yaml",
		Containers: []manifest.Container{
			{
				Name:              "api",
				Image:             "ghcr.io/org/api:1.0.0",
				HasLimits:         true,
				HasReadinessProbe: true,
				HasLivenessProbe:  true,
			},
		},
	}
	findings := (&Runner{}).Evaluate([]manifest.Resource{res})
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %+v", findings)
	}
}
