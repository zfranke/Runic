package process

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"runic/internal/model"
)

// Lister allows injecting a fake process list for tests.
type Lister interface {
	IsRunning(ctx context.Context, name string) (bool, error)
}

type CLILister struct{}

func (l CLILister) IsRunning(ctx context.Context, name string) (bool, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(ctx, "tasklist", "/FI", fmt.Sprintf("IMAGENAME eq %s", name), "/NH")
	default:
		cmd = exec.CommandContext(ctx, "pgrep", "-x", name)
	}

	out, err := cmd.Output()
	if err != nil {
		// pgrep exits 1 when no processes match — not an error condition
		return false, nil
	}

	switch runtime.GOOS {
	case "windows":
		return strings.Contains(strings.ToLower(string(out)), strings.ToLower(name)), nil
	default:
		return strings.TrimSpace(string(out)) != "", nil
	}
}

type Checker struct {
	Lister Lister
}

func NewChecker() Checker {
	return Checker{Lister: CLILister{}}
}

func (c Checker) Type() model.CheckType {
	return model.CheckProcess
}

func (c Checker) Execute(ctx context.Context, serviceName string, check model.Check) model.Result {
	lister := c.Lister
	if lister == nil {
		lister = CLILister{}
	}

	running, err := lister.IsRunning(ctx, check.Target)
	if err != nil {
		return model.Result{Service: serviceName, Check: check, Pass: false, Message: err.Error()}
	}

	pass := !check.Expectation.MustBeRunning || running
	msg := "running"
	if !running {
		msg = "not running"
	}
	return model.Result{Service: serviceName, Check: check, Pass: pass, Message: msg}
}
