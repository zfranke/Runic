package checks

import (
	"context"
	"fmt"

	"runic/internal/model"
)

type Checker interface {
	Type() model.CheckType
	Execute(ctx context.Context, serviceName string, check model.Check) model.Result
}

type Executor struct {
	checkers map[model.CheckType]Checker
}

func NewExecutor(available ...Checker) *Executor {
	m := make(map[model.CheckType]Checker)
	for _, checker := range available {
		m[checker.Type()] = checker
	}
	return &Executor{checkers: m}
}

func (e *Executor) ExecuteSpec(ctx context.Context, spec model.Spec) []model.Result {
	var results []model.Result
	for _, service := range spec.Services {
		for _, check := range service.Checks {
			checker, ok := e.checkers[check.Type]
			if !ok {
				results = append(results, model.Result{
					Service: service.Name,
					Check:   check,
					Pass:    false,
					Message: fmt.Sprintf("no checker registered for %s", check.Type),
				})
				continue
			}
			results = append(results, checker.Execute(ctx, service.Name, check))
		}
	}
	return results
}
