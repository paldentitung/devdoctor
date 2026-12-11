package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/paldentitung/devdoctor/internal/analyze"
	"github.com/paldentitung/devdoctor/internal/detect"
	"github.com/paldentitung/devdoctor/internal/registry"
	"github.com/paldentitung/devdoctor/internal/runner"
)

// version is overridden at build time:
//
//	go build -ldflags "-X main.version=0.1.0"
var version = "dev"

func main() {
	jsonOutput := flag.Bool("json", false, "print results as JSON")
	noColor := flag.Bool("no-color", false, "disable colored output")
	showVersion := flag.Bool("version", false, "print devdoctor's version and exit")
	only := flag.String("only", "", "run only the group with this name (e.g. runtimes)")
	typeFlag := flag.String("type", "", "comma-separated project types to check instead of auto-detecting (node,typescript,python,go,docker)")
	flag.Parse()

	if *showVersion {
		fmt.Println("devdoctor", version)
		return
	}

	useColor = colorEnabled(*noColor)

	use, _, err := resolveTypes(*typeFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	analyses := analyze.Analyze(".", use)

	results := runner.Run(runner.Select(registry.Default(analyses), use))

	if *only != "" {
		results = filterGroups(results, *only)
		if len(results) == 0 {
			fmt.Fprintf(os.Stderr, "no group matches %q\n", *only)
			os.Exit(2)
		}
	}

	summary := runner.Summarize(results)

	if *jsonOutput {
		printJSON(results)
	} else {
		fmt.Println("DevDoctor")
		fmt.Println("----------------------------------------")

		printProject(analyses)

		fmt.Println("Project Requirements")
		fmt.Println("----------------------------------------")
		printAnalysis(analyses)

		fmt.Println("Environment Check")
		fmt.Println("----------------------------------------")
		printResults(results)

		fmt.Println("Issues Found")
		fmt.Println("----------------------------------------")
		printIssues(results)

		fmt.Println("----------------------------------------")
		printSummary(summary.Passed, summary.Warnings, summary.Failed)
	}

	if summary.Failed > 0 {
		os.Exit(1)
	}
}

// resolveTypes uses the --type flag if given, otherwise auto-detects
// from marker files in the current directory.
func resolveTypes(flagValue string) (use []detect.Type, detected []detect.Type, err error) {
	detected = detect.Detect(".")
	if flagValue == "" {
		return detected, detected, nil
	}
	use, err = detect.Parse(flagValue)
	return use, detected, err
}

// printAnalysis shows what was read from the project's own files.
func printAnalysis(analyses []analyze.Analysis) {
	for _, a := range analyses {
		fmt.Printf("%s project:\n", projectDisplayName(a.Type))
		for _, f := range a.Frameworks {
			fmt.Printf("  Framework:       %s  (%s)\n", f.Name, f.Evidence)
		}
		if a.PackageManager != "" {
			fmt.Printf("  Package manager: %s\n", a.PackageManager)
		}
		if a.Requires != nil {
			fmt.Printf("  Requires:        %s %s  (%s)\n", a.Requires.Tool, a.Requires.Raw, a.Requires.Source)
		}
		for _, w := range a.Warnings {
			fmt.Printf("  Warning:         %s\n", w)
		}
	}
	if len(analyses) > 0 {
		fmt.Println()
	}
}

// filterGroups keeps only groups whose name matches (case-insensitive).
func filterGroups(groups []runner.GroupResult, name string) []runner.GroupResult {
	var out []runner.GroupResult
	for _, g := range groups {
		if strings.EqualFold(g.Name, name) {
			out = append(out, g)
		}
	}
	return out
}

func printJSON(results []runner.GroupResult) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(results); err != nil {
		fmt.Fprintln(os.Stderr, "failed to encode JSON:", err)
		os.Exit(1)
	}
}

func printProject(analyses []analyze.Analysis) {
	if len(analyses) == 0 {
		fmt.Println("Analyzing project: Unknown")
		fmt.Println()
		return
	}

	names := make([]string, 0, len(analyses))

	for _, a := range analyses {
		names = append(names, projectDisplayName(a.Type))
	}

	fmt.Println("Analyzing project:", strings.Join(names, ", "))
	fmt.Println()
}

func projectDisplayName(t detect.Type) string {
	switch t {
	case detect.Go:
		return "Go"
	case detect.Node:
		return "Node.js"
	case detect.TypeScript:
		return "TypeScript"
	case detect.Python:
		return "Python"
	case detect.Docker:
		return "Docker"
	default:
		return string(t)
	}
}
