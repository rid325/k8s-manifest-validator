package rules

import (
	"fmt"
	"strings"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
)

// NoLatestTagRule flags containers using `:latest` or omitting an image tag.
type NoLatestTagRule struct{}

func (NoLatestTagRule) ID() string { return "K8S001" }

func (r NoLatestTagRule) Check(res manifest.Resource) []manifest.Finding {
	var out []manifest.Finding
	for _, c := range res.Containers {
		if c.Image == "" {
			continue
		}
		if strings.HasSuffix(c.Image, ":latest") || !strings.Contains(c.Image, ":") && !strings.Contains(c.Image, "@sha256:") {
			out = append(out, manifest.Finding{
				RuleID:   r.ID(),
				Severity: manifest.SeverityError,
				File:     res.File,
				Resource: resourceLabel(res),
				Message:  fmt.Sprintf("container %q uses mutable or untagged image %q", c.Name, c.Image),
			})
		}
	}
	return out
}

// RequireLimitsRule enforces resource limits on all containers.
type RequireLimitsRule struct{}

func (RequireLimitsRule) ID() string { return "K8S002" }

func (r RequireLimitsRule) Check(res manifest.Resource) []manifest.Finding {
	var out []manifest.Finding
	for _, c := range res.Containers {
		if !c.HasLimits {
			out = append(out, manifest.Finding{
				RuleID:   r.ID(),
				Severity: manifest.SeverityWarning,
				File:     res.File,
				Resource: resourceLabel(res),
				Message:  fmt.Sprintf("container %q is missing resources.limits", c.Name),
			})
		}
	}
	return out
}

// RequireProbesRule checks Deployments for readiness and liveness probes.
type RequireProbesRule struct{}

func (RequireProbesRule) ID() string { return "K8S003" }

func (r RequireProbesRule) Check(res manifest.Resource) []manifest.Finding {
	if res.Kind != "Deployment" && res.Kind != "StatefulSet" {
		return nil
	}
	var out []manifest.Finding
	for _, c := range res.Containers {
		if !c.HasReadinessProbe {
			out = append(out, manifest.Finding{
				RuleID:   r.ID(),
				Severity: manifest.SeverityWarning,
				File:     res.File,
				Resource: resourceLabel(res),
				Message:  fmt.Sprintf("container %q is missing readinessProbe", c.Name),
			})
		}
		if !c.HasLivenessProbe {
			out = append(out, manifest.Finding{
				RuleID:   r.ID(),
				Severity: manifest.SeverityWarning,
				File:     res.File,
				Resource: resourceLabel(res),
				Message:  fmt.Sprintf("container %q is missing livenessProbe", c.Name),
			})
		}
	}
	return out
}

// NoPrivilegedRule rejects containers running with privileged: true.
type NoPrivilegedRule struct{}

func (NoPrivilegedRule) ID() string { return "K8S004" }

func (r NoPrivilegedRule) Check(res manifest.Resource) []manifest.Finding {
	var out []manifest.Finding
	for _, c := range res.Containers {
		if c.Privileged {
			out = append(out, manifest.Finding{
				RuleID:   r.ID(),
				Severity: manifest.SeverityError,
				File:     res.File,
				Resource: resourceLabel(res),
				Message:  fmt.Sprintf("container %q must not run as privileged", c.Name),
			})
		}
	}
	return out
}

// RequireNamespaceRule requires explicit metadata.namespace.
type RequireNamespaceRule struct{}

func (RequireNamespaceRule) ID() string { return "K8S005" }

func (r RequireNamespaceRule) Check(res manifest.Resource) []manifest.Finding {
	if res.Kind == "Namespace" || res.Kind == "ClusterRole" || res.Kind == "ClusterRoleBinding" {
		return nil
	}
	if res.Namespace == "" {
		return []manifest.Finding{{
			RuleID:   r.ID(),
			Severity: manifest.SeverityWarning,
			File:     res.File,
			Resource: resourceLabel(res),
			Message:  "resource should specify an explicit metadata.namespace",
		}}
	}
	return nil
}
