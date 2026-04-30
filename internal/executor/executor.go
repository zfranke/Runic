package executor

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"runic/internal/model"
)

// StepResult holds the outcome of one command within a step.
type StepResult struct {
	RuneName string
	StepName string
	Command  string
	Output   string
	Duration time.Duration
	Err      error
	Planned  bool // true in plan mode: nothing was executed
}

// Engine plans and executes runes.
type Engine struct{}

// Plan returns what would run without executing anything.
func (e *Engine) Plan(r model.Rune) []StepResult {
	ordered := orderSteps(r.Steps)
	var results []StepResult
	for _, step := range ordered {
		for _, cmd := range step.Commands {
			results = append(results, StepResult{
				RuneName: r.Name,
				StepName: step.Name,
				Command:  cmd,
				Planned:  true,
			})
		}
	}
	return results
}

// Run executes an action rune's steps in dependency order.
func (e *Engine) Run(ctx context.Context, r model.Rune) []StepResult {
	ordered := orderSteps(r.Steps)
	completed := map[string]bool{}
	var results []StepResult
	for _, step := range ordered {
		var missing string
		for _, dep := range step.DependsOn {
			if !completed[dep] {
				missing = dep
				break
			}
		}
		if missing != "" {
			results = append(results, StepResult{
				RuneName: r.Name,
				StepName: step.Name,
				Command:  "(skipped)",
				Err:      fmt.Errorf("dependency %q did not complete", missing),
			})
			continue
		}
		ok := true
		for _, cmd := range step.Commands {
			start := time.Now()
			out, err := runShell(ctx, cmd)
			dur := time.Since(start)
			results = append(results, StepResult{
				RuneName: r.Name,
				StepName: step.Name,
				Command:  cmd,
				Output:   strings.TrimSpace(out),
				Duration: dur,
				Err:      err,
			})
			if err != nil {
				ok = false
				break
			}
		}
		if ok {
			completed[step.Name] = true
		}
	}
	return results
}

// Watch reads lines from src and fires trigger reactions on matches.
// It returns when ctx is cancelled or src reaches EOF.
func (e *Engine) Watch(ctx context.Context, r model.Rune, src io.Reader) error {
	scanner := bufio.NewScanner(src)
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := scanner.Text()
		fmt.Println(line)
		for _, w := range r.Watches {
			for _, trigger := range w.Triggers {
				if matchesTrigger(trigger, line) {
					for _, cmd := range trigger.Commands {
						out, err := runShell(ctx, cmd)
						out = strings.TrimSpace(out)
						if err != nil {
							fmt.Printf("  [%s] ERROR: %v\n", trigger.Value, err)
						} else if out != "" {
							fmt.Printf("  [%s] %s\n", trigger.Value, out)
						}
					}
				}
			}
		}
	}
}

func matchesTrigger(t model.Trigger, line string) bool {
	switch t.Condition {
	case "contains":
		return strings.Contains(line, t.Value)
	default:
		return false
	}
}

func runShell(ctx context.Context, command string) (string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

// orderSteps topologically sorts steps by DependsOn.
func orderSteps(steps []model.Step) []model.Step {
	index := make(map[string]model.Step, len(steps))
	for _, s := range steps {
		index[s.Name] = s
	}
	visited := map[string]bool{}
	var ordered []model.Step
	var visit func(name string)
	visit = func(name string) {
		if visited[name] {
			return
		}
		visited[name] = true
		s, ok := index[name]
		if !ok {
			return
		}
		for _, dep := range s.DependsOn {
			visit(dep)
		}
		ordered = append(ordered, s)
	}
	for _, s := range steps {
		visit(s.Name)
	}
	return ordered
}
