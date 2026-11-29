package manifest

import (
	"bufio"
	"io"
	"strings"
)

// Parse reads one or more YAML documents separated by `---`.
func Parse(file string, r io.Reader) ([]Resource, error) {
	scanner := bufio.NewScanner(r)
	var docLines []string
	var resources []Resource

	flush := func() {
		if len(docLines) == 0 {
			return
		}
		if res, ok := parseDoc(file, docLines); ok {
			resources = append(resources, res)
		}
		docLines = nil
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			flush()
			continue
		}
		docLines = append(docLines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	flush()
	return resources, nil
}

func parseDoc(file string, lines []string) (Resource, bool) {
	res := Resource{
		File:   file,
		Labels: map[string]string{},
	}
	var section string
	var current *Container

	flushContainer := func() {
		if current != nil {
			res.Containers = append(res.Containers, *current)
			current = nil
		}
	}

	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))

		if indent == 0 {
			flushContainer()
			section = ""
			k, v := splitKV(trimmed)
			switch k {
			case "apiVersion":
				res.APIVersion = v
			case "kind":
				res.Kind = v
			case "metadata":
				section = "metadata"
			case "spec":
				section = "spec"
			}
			continue
		}

		if section == "metadata" {
			k, v := splitKV(trimmed)
			if k == "name" && res.Name == "" {
				res.Name = v
			} else if k == "namespace" && res.Namespace == "" {
				res.Namespace = v
			} else if k == "labels" {
				section = "metadata.labels"
			}
			continue
		}

		if section == "metadata.labels" {
			if indent <= 2 {
				section = "metadata"
				k, v := splitKV(trimmed)
				if k == "name" && res.Name == "" {
					res.Name = v
				} else if k == "namespace" && res.Namespace == "" {
					res.Namespace = v
				}
				continue
			}
			k, v := splitKV(trimmed)
			if k != "" && v != "" {
				res.Labels[k] = v
			}
			continue
		}

		if strings.HasPrefix(trimmed, "- name:") {
			flushContainer()
			_, v := splitKV(strings.TrimPrefix(trimmed, "- "))
			current = &Container{Name: v}
			continue
		}

		if current != nil {
			k, v := splitKV(trimmed)
			switch k {
			case "image":
				current.Image = v
			case "privileged":
				current.Privileged = strings.EqualFold(v, "true")
			case "limits":
				current.HasLimits = true
			case "requests":
				current.HasRequests = true
			case "readinessProbe":
				current.HasReadinessProbe = true
			case "livenessProbe":
				current.HasLivenessProbe = true
			}
		}
	}
	flushContainer()

	if res.Kind == "" {
		return Resource{}, false
	}
	return res, true
}

func splitKV(s string) (string, string) {
	idx := strings.IndexByte(s, ':')
	if idx < 0 {
		return "", ""
	}
	k := strings.TrimSpace(s[:idx])
	v := strings.TrimSpace(s[idx+1:])
	v = strings.Trim(v, `"'`)
	return k, v
}
