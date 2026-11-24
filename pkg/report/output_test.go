package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
)

func TestFormatTextEmpty(t *testing.T) {
	if got := FormatText(nil); !strings.Contains(got, "All manifests passed") {
		t.Fatalf("unexpected empty report: %q", got)
	}
}

func TestFormatTextAndJSON(t *testing.T) {
	findings := []manifest.Finding{
		{RuleID: "K8S001", Severity: manifest.SeverityError, File: "app.yaml", Resource: "Deployment/app", Message: "mutable tag"},
	}
	txt := FormatText(findings)
	if !strings.Contains(txt, "K8S001 [ERROR]") || !strings.Contains(txt, "Total findings: 1") {
		t.Fatalf("unexpected text output:\n%s", txt)
	}
	raw, err := FormatJSON(findings)
	if err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}
	var out []manifest.Finding
	if err := json.Unmarshal([]byte(raw), &out); err != nil || len(out) != 1 {
		t.Fatalf("unexpected json output: %s (err=%v)", raw, err)
	}
}
