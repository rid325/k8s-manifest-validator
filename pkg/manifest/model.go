package manifest

// Severity categorizes rule violations.
type Severity string

const (
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

// Resource represents a simplified Kubernetes manifest document.
type Resource struct {
	APIVersion string
	Kind       string
	Name       string
	Namespace  string
	Labels     map[string]string
	Containers []Container
	File       string
	Line       int
}

// Container holds security, image, probe, and resource metadata.
type Container struct {
	Name               string
	Image              string
	Privileged         bool
	HasLimits          bool
	HasRequests        bool
	HasReadinessProbe  bool
	HasLivenessProbe   bool
}

// Finding represents a policy violation detected in a manifest.
type Finding struct {
	RuleID   string   `json:"rule_id"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Resource string   `json:"resource"`
	Message  string   `json:"message"`
}
