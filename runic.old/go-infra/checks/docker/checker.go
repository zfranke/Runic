package docker

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"runic/internal/model"
)

// Runner is an interface for docker inspect and restart calls, injectable for tests.
type Runner interface {
	RunInspect(ctx context.Context, container, format string) (string, error)
	RunRestart(ctx context.Context, container string) error
}

type CLIRunner struct{}

func (r CLIRunner) RunInspect(ctx context.Context, container, format string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", "inspect", "-f", format, container)
	out, err := cmd.CombinedOutput()
	if err != nil {
		trimmed := strings.TrimSpace(string(out))
		if trimmed == "" {
			trimmed = err.Error()
		}
		return "", fmt.Errorf("%s", trimmed)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r CLIRunner) RunRestart(ctx context.Context, container string) error {
	cmd := exec.CommandContext(ctx, "docker", "restart", container)
	out, err := cmd.CombinedOutput()
	if err != nil {
		trimmed := strings.TrimSpace(string(out))
		if trimmed == "" {
			trimmed = err.Error()
		}
		return fmt.Errorf("%s", trimmed)
	}
	return nil
}

type Checker struct {
	Runner    Runner
	Timeout   time.Duration
	Remediate bool
}

func NewChecker(remediate bool) Checker {
	return Checker{Runner: CLIRunner{}, Timeout: 5 * time.Second, Remediate: remediate}
}

func (c Checker) Type() model.CheckType {
	return model.CheckDockerContainer
}

func (c Checker) Execute(ctx context.Context, serviceName string, check model.Check) model.Result {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	runner := c.Runner
	if runner == nil {
		runner = CLIRunner{}
	}

	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var issues []string

	if check.Expectation.MustBeRunning {
		out, err := runner.RunInspect(cctx, check.Target, "{{.State.Running}}")
		if err != nil {
			return model.Result{Service: serviceName, Check: check, Pass: false, Message: err.Error()}
		}
		if !strings.EqualFold(out, "true") {
			issues = append(issues, "not running")
		}
	}

	if check.Expectation.ExpectedImage != "" {
		img, err := runner.RunInspect(cctx, check.Target, "{{.Config.Image}}")
		if err != nil {
			issues = append(issues, fmt.Sprintf("image check failed: %v", err))
		} else if img != check.Expectation.ExpectedImage {
			issues = append(issues, fmt.Sprintf("image=%s expected=%s", img, check.Expectation.ExpectedImage))
		}
	}

	if check.Expectation.ExpectedHealth != "" {
		health, err := runner.RunInspect(cctx, check.Target, "{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}")
		if err != nil {
			issues = append(issues, fmt.Sprintf("health check failed: %v", err))
		} else if health != check.Expectation.ExpectedHealth {
			issues = append(issues, fmt.Sprintf("health=%s expected=%s", health, check.Expectation.ExpectedHealth))
		}
	}

	pass := len(issues) == 0
	msg := "ok"
	if !pass {
		msg = strings.Join(issues, "; ")
	}

	if !pass && c.Remediate {
		for _, action := range check.Actions {
			if action.Type == "restart" {
				if err := runner.RunRestart(cctx, check.Target); err != nil {
					msg += fmt.Sprintf(" [restart failed: %v]", err)
				} else {
					msg += " [restarted]"
				}
			}
		}
	}

	return model.Result{Service: serviceName, Check: check, Pass: pass, Message: msg}
}
