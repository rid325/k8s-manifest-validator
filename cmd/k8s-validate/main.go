package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/rid325/k8s-manifest-validator/pkg/manifest"
	"github.com/rid325/k8s-manifest-validator/pkg/report"
	"github.com/rid325/k8s-manifest-validator/pkg/rules"
)

func main() {
	format := flag.String("format", "text", "output format: text or json")
	disable := flag.String("disable", "", "comma-separated rule IDs to disable")
	flag.Parse()

	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "usage: k8s-validate [flags] <manifest.yaml>...")
		os.Exit(2)
	}

	disabled := map[string]bool{}
	for _, id := range strings.Split(*disable, ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			disabled[id] = true
		}
	}

	var all []manifest.Resource
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: %v\n", path, err)
			os.Exit(1)
		}
		docs, err := manifest.Parse(path, f)
		_ = f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", path, err)
			os.Exit(1)
		}
		all = append(all, docs...)
	}

	findings := (&rules.Runner{Disabled: disabled}).Evaluate(all)
	if *format == "json" {
		out, err := report.FormatJSON(findings)
		if err != nil {
			fmt.Fprintf(os.Stderr, "format json: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(out)
	} else {
		fmt.Print(report.FormatText(findings))
	}

	for _, f := range findings {
		if f.Severity == manifest.SeverityError {
			os.Exit(1)
		}
	}
}
