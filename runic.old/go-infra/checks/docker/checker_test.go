package docker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"runic/internal/model"
)

type fakeRunner struct {
	inspectResponses map[string]string // format substring -> response
	restartErr       error
	err              error
}

func (f fakeRunner) RunInspect(_ context.Context, _, format string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	for k, v := range f.inspectResponses {
		if strings.Contains(format, k) {
			return v, nil
		}
	}
	return "", nil
}

func (f fakeRunner) RunRestart(_ context.Context, _ string) error {
	return f.restartErr
}

func baseCheck() model.Check {
	return model.Check{
		Type:   model.CheckDockerContainer,
		Target: "jellyfin",
		Expectation: model.Expectation{
			MustBeRunning: true,
		},
	}
}

func TestDockerCheckerPass(t *testing.T) {
	r := fakeRunner{inspectResponses: map[string]string{"Running": "true"}}
	result := Checker{Runner: r}.Execute(context.Background(), "svc", baseCheck())
	if !result.Pass {
		t.Fatalf("expected pass, got %+v", result)
	}
}

func TestDockerCheckerNotRunning(t *testing.T) {
	r := fakeRunner{inspectResponses: map[string]string{"Running": "false"}}
	result := Checker{Runner: r}.Execute(context.Background(), "svc", baseCheck())
	if result.Pass {
		t.Fatalf("expected fail when not running")
	}
}

func TestDockerCheckerError(t *testing.T) {
	r := fakeRunner{err: errors.New("docker unavailable")}
	result := Checker{Runner: r}.Execute(context.Background(), "svc", baseCheck())
	if result.Pass {
		t.Fatalf("expected fail on error")
	}
}

func TestDockerCheckerImageMismatch(t *testing.T) {
	r := fakeRunner{inspectResponses: map[string]string{
		"Running": "true",
		"Image":   "jellyfin/jellyfin:old",
	}}
	chk := baseCheck()
	chk.Expectation.ExpectedImage = "jellyfin/jellyfin:latest"
	result := Checker{Runner: r}.Execute(context.Background(), "svc", chk)
	if result.Pass {
		t.Fatalf("expected fail on image mismatch, got %+v", result)
	}
	if !strings.Contains(result.Message, "image=") {
		t.Fatalf("expected image mismatch message, got %q", result.Message)
	}
}

func TestDockerCheckerHealthMismatch(t *testing.T) {
	r := fakeRunner{inspectResponses: map[string]string{
		"Running": "true",
		"Health":  "starting",
	}}
	chk := baseCheck()
	chk.Expectation.ExpectedHealth = "healthy"
	result := Checker{Runner: r}.Execute(context.Background(), "svc", chk)
	if result.Pass {
		t.Fatalf("expected fail on health mismatch")
	}
}

func TestDockerCheckerRestartActionOnFail(t *testing.T) {
	r := fakeRunner{inspectResponses: map[string]string{"Running": "false"}}
	chk := baseCheck()
	chk.Actions = []model.Action{{Type: "restart"}}
	result := Checker{Runner: r, Remediate: true}.Execute(context.Background(), "svc", chk)
	if result.Pass {
		t.Fatalf("check should still fail even after restart")
	}
	if !strings.Contains(result.Message, "restarted") {
		t.Fatalf("expected restarted in message, got %q", result.Message)
	}
}
