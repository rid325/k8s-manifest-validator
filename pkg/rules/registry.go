package rules

import "github.com/rid325/k8s-manifest-validator/pkg/manifest"

// Rule validates a single Kubernetes Resource and returns findings.
type Rule interface {
	ID() string
	Check(res manifest.Resource) []manifest.Finding
}

// DefaultRules returns all built-in manifest validation rules.
func DefaultRules() []Rule {
	return []Rule{
		NoLatestTagRule{},
		RequireLimitsRule{},
		RequireProbesRule{},
		NoPrivilegedRule{},
		RequireNamespaceRule{},
	}
}

// Runner executes enabled rules across parsed resources.
type Runner struct {
	Rules    []Rule
	Disabled map[string]bool
}

// Evaluate checks all resources and returns every detected finding.
func (r *Runner) Evaluate(resources []manifest.Resource) []manifest.Finding {
	rules := r.Rules
	if len(rules) == 0 {
		rules = DefaultRules()
	}
	var findings []manifest.Finding
	for _, res := range resources {
		for _, rule := range rules {
			if r.Disabled != nil && r.Disabled[rule.ID()] {
				continue
			}
			findings = append(findings, rule.Check(res)...)
		}
	}
	return findings
}

func resourceLabel(res manifest.Resource) string {
	if res.Name == "" {
		return res.Kind
	}
	return res.Kind + "/" + res.Name
}
