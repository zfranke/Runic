package process

import (
	"context"
	"errors"
	"testing"

	"runic/internal/model"
)

type fakeLister struct {
	running bool
	err     error
}

func (f fakeLister) IsRunning(_ context.Context, _ string) (bool, error) {
	return f.running, f.err
}

func processCheck() model.Check {
	return model.Check{
		Type:        model.CheckProcess,
		Target:      "nginx",
		Expectation: model.Expectation{MustBeRunning: true},
	}
}

func TestProcessCheckerPass(t *testing.T) {
	result := Checker{Lister: fakeLister{running: true}}.Execute(context.Background(), "svc", processCheck())
	if !result.Pass {
		t.Fatalf("expected pass, got %+v", result)
	}
}

func TestProcessCheckerFail(t *testing.T) {
	result := Checker{Lister: fakeLister{running: false}}.Execute(context.Background(), "svc", processCheck())
	if result.Pass {
		t.Fatalf("expected fail when process not running")
	}
}

func TestProcessCheckerError(t *testing.T) {
	result := Checker{Lister: fakeLister{err: errors.New("permission denied")}}.Execute(context.Background(), "svc", processCheck())
	if result.Pass {
		t.Fatalf("expected fail on lister error")
	}
}
