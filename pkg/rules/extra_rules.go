package rules

import (
	"fmt"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
)

// RequireAppLabelRule checks that resources carry an `app` label.
type RequireAppLabelRule struct{}

func (RequireAppLabelRule) ID() string { return "K8S006" }

func (r RequireAppLabelRule) Check(res manifest.Resource) []manifest.Finding {
	if res.Labels["app"] == "" && res.Labels["app.kubernetes.io/name"] == "" {
		return []manifest.Finding{{
			RuleID:   r.ID(),
			Severity: manifest.SeverityWarning,
			File:     res.File,
			Resource: resourceLabel(res),
			Message:  "metadata.labels should include app or app.kubernetes.io/name",
		}}
	}
	return nil
}

// RequireRequestsRule checks that containers declare resources.requests.
type RequireRequestsRule struct{}

func (RequireRequestsRule) ID() string { return "K8S007" }

func (r RequireRequestsRule) Check(res manifest.Resource) []manifest.Finding {
	var out []manifest.Finding
	for _, c := range res.Containers {
		if !c.HasRequests {
			out = append(out, manifest.Finding{
				RuleID:   r.ID(),
				Severity: manifest.SeverityWarning,
				File:     res.File,
				Resource: resourceLabel(res),
				Message:  fmt.Sprintf("container %q is missing resources.requests", c.Name),
			})
		}
	}
	return out
}
