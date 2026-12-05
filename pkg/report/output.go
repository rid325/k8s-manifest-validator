package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
)

// FormatText renders findings in linter style.
func FormatText(findings []manifest.Finding) string {
	if len(findings) == 0 {
		return "All manifests passed validation.\n"
	}
	var b strings.Builder
	for _, f := range findings {
		fmt.Fprintf(&b, "%s [%s] %s (%s): %s\n", f.RuleID, strings.ToUpper(string(f.Severity)), f.File, f.Resource, f.Message)
	}
	fmt.Fprintf(&b, "Total findings: %d\n", len(findings))
	return b.String()
}

// FormatJSON renders findings as pretty JSON.
func FormatJSON(findings []manifest.Finding) (string, error) {
	raw, err := json.MarshalIndent(findings, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
