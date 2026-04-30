package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"runic/internal/executor"
	"runic/internal/model"
	"runic/internal/parser"
)

func main() {
	if len(os.Args) < 3 {
		printUsage()
		os.Exit(1)
	}
	subcmd := os.Args[1]
	filePath := os.Args[2]
	runeName := ""
	if len(os.Args) >= 4 {
		runeName = os.Args[3]
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	spec, err := parser.Parse(string(content))
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	switch subcmd {
	case "list":
		cmdList(spec)
	case "plan":
		cmdPlan(spec, runeName)
	case "run":
		cmdRun(spec, runeName)
	case "watch":
		cmdWatch(spec, runeName)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", subcmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: runic <command> <file.runic> [rune-name]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  list   <file.runic>            list all runes")
	fmt.Fprintln(os.Stderr, "  plan   <file.runic> [rune]     show what would run")
	fmt.Fprintln(os.Stderr, "  run    <file.runic> [rune]     execute rune steps")
	fmt.Fprintln(os.Stderr, "  watch  <file.runic> [rune]     react to stdin events")
}

func cmdList(spec model.Spec) {
	fmt.Println("runes:")
	for _, r := range spec.Runes {
		desc := r.Description
		if desc == "" {
			desc = "-"
		}
		fmt.Printf("  %-20s [%s]  %s\n", r.Name, r.Kind, desc)
	}
}

func cmdPlan(spec model.Spec, name string) {
	r, ok := findRune(spec, name)
	if !ok {
		os.Exit(1)
	}
	eng := &executor.Engine{}
	results := eng.Plan(r)
	fmt.Printf("Plan: %s\n", r.Name)
	curStep := ""
	for _, res := range results {
		if res.StepName != curStep {
			curStep = res.StepName
			fmt.Printf("\n  step: %s\n", curStep)
		}
		fmt.Printf("    $ %s\n", res.Command)
	}
	fmt.Println()
}

func cmdRun(spec model.Spec, name string) {
	r, ok := findRune(spec, name)
	if !ok {
		os.Exit(1)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	eng := &executor.Engine{}
	results := eng.Run(ctx, r)
	failed := false
	curStep := ""
	for _, res := range results {
		if res.StepName != curStep {
			curStep = res.StepName
			fmt.Printf("\nstep: %s\n", curStep)
		}
		status := "OK  "
		if res.Err != nil {
			status = "FAIL"
			failed = true
		}
		fmt.Printf("  [%s] %s (%s)\n", status, res.Command, res.Duration.Round(1000000))
		if res.Output != "" {
			for _, line := range strings.Split(res.Output, "\n") {
				fmt.Printf("         %s\n", line)
			}
		}
		if res.Err != nil {
			fmt.Printf("         error: %v\n", res.Err)
		}
	}
	fmt.Println()
	if failed {
		os.Exit(1)
	}
}

func cmdWatch(spec model.Spec, name string) {
	r, ok := findRune(spec, name)
	if !ok {
		os.Exit(1)
	}
	if r.Kind != model.KindWatch {
		fmt.Fprintf(os.Stderr, "rune %q is kind %q, not a watch rune\n", r.Name, r.Kind)
		os.Exit(1)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	var src io.Reader
	if len(r.Watches) > 0 && r.Watches[0].Source != "stdin" {
		path := strings.TrimPrefix(r.Watches[0].Source, "file:")
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening watch source: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		src = f
	} else {
		src = os.Stdin
	}
	fmt.Printf("Watching %s (Ctrl+C to stop)\n", r.Name)
	eng := &executor.Engine{}
	if err := eng.Watch(ctx, r, src); err != nil {
		fmt.Fprintf(os.Stderr, "watch error: %v\n", err)
		os.Exit(1)
	}
}

func findRune(spec model.Spec, name string) (model.Rune, bool) {
	if name == "" {
		if len(spec.Runes) == 1 {
			return spec.Runes[0], true
		}
		if len(spec.Runes) == 0 {
			fmt.Fprintln(os.Stderr, "error: no runes defined in file")
			return model.Rune{}, false
		}
		fmt.Fprintln(os.Stderr, "error: multiple runes -- specify a rune name:")
		for _, r := range spec.Runes {
			fmt.Fprintf(os.Stderr, "  %s\n", r.Name)
		}
		return model.Rune{}, false
	}
	for _, r := range spec.Runes {
		if r.Name == name {
			return r, true
		}
	}
	fmt.Fprintf(os.Stderr, "error: rune %q not found\n", name)
	return model.Rune{}, false
}
