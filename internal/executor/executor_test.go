package executor

import (
	"context"
	"strings"
	"testing"

	"runic/internal/model"
)

func TestPlanDoesNotExecute(t *testing.T) {
	r := model.Rune{Name: "test", Kind: model.KindAction, Steps: []model.Step{{Name: "greet", Commands: []string{"echo hello", "echo world"}}}}
	results := (&Engine{}).Plan(r)
	if len(results) != 2 {
		t.Fatalf("expected 2 plan results, got %d", len(results))
	}
	for _, res := range results {
		if !res.Planned {
			t.Fatalf("expected Planned=true")
		}
		if res.Output != "" || res.Err != nil {
			t.Fatalf("plan should not produce output or errors")
		}
	}
}

func TestRunExecutesCommand(t *testing.T) {
	r := model.Rune{Name: "test", Kind: model.KindAction, Steps: []model.Step{{Name: "greet", Commands: []string{"echo hello"}}}}
	results := (&Engine{}).Run(context.Background(), r)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Err != nil {
		t.Fatalf("expected success, got: %v", results[0].Err)
	}
	if !strings.Contains(results[0].Output, "hello") {
		t.Fatalf("expected hello in output, got %q", results[0].Output)
	}
}

func TestRunBlocksDependentOnFailure(t *testing.T) {
	r := model.Rune{Name: "test", Kind: model.KindAction, Steps: []model.Step{
		{Name: "fail", Commands: []string{"exit 1"}},
		{Name: "dependent", Commands: []string{"echo unreachable"}, DependsOn: []string{"fail"}},
	}}
	results := (&Engine{}).Run(context.Background(), r)
	if results[0].Err == nil {
		t.Fatalf("expected fail step to error")
	}
	if results[1].Err == nil {
		t.Fatalf("expected dependent to be blocked")
	}
	if results[1].Output != "" {
		t.Fatalf("blocked step should have no output")
	}
}

func TestOrderStepsRespectsDependsOn(t *testing.T) {
	steps := []model.Step{
		{Name: "c", DependsOn: []string{"b"}},
		{Name: "a"},
		{Name: "b", DependsOn: []string{"a"}},
	}
	ordered := orderSteps(steps)
	pos := map[string]int{}
	for i, s := range ordered {
		pos[s.Name] = i
	}
	if !(pos["a"] < pos["b"] && pos["b"] < pos["c"]) {
		names := make([]string, len(ordered))
		for i, s := range ordered {
			names[i] = s.Name
		}
		t.Fatalf("expected a < b < c, got %v", names)
	}
}

func TestMatchesTriggerContains(t *testing.T) {
	trig := model.Trigger{Condition: "contains", Value: "ERROR"}
	if !matchesTrigger(trig, "2026-01-01 ERROR went wrong") {
		t.Fatal("expected match")
	}
	if matchesTrigger(trig, "2026-01-01 INFO all good") {
		t.Fatal("expected no match")
	}
}
