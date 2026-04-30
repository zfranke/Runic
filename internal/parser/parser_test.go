package parser

import (
	"testing"

	"runic/internal/model"
)

func TestParseActionRune(t *testing.T) {
	input := `
rune deploy {
  description "Deploy the app"

  step "build" {
    run "make build"
  }

  step "push" {
    depends_on "build"
    run "docker push myapp:latest"
  }
}`
	spec, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(spec.Runes) != 1 {
		t.Fatalf("expected 1 rune, got %d", len(spec.Runes))
	}
	r := spec.Runes[0]
	if r.Name != "deploy" {
		t.Fatalf("unexpected name: %s", r.Name)
	}
	if r.Description != "Deploy the app" {
		t.Fatalf("unexpected description: %s", r.Description)
	}
	if r.Kind != model.KindAction {
		t.Fatalf("expected KindAction, got %s", r.Kind)
	}
	if len(r.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(r.Steps))
	}
	if r.Steps[0].Name != "build" || r.Steps[0].Commands[0] != "make build" {
		t.Fatalf("unexpected step 0: %+v", r.Steps[0])
	}
	if r.Steps[1].Name != "push" || r.Steps[1].DependsOn[0] != "build" {
		t.Fatalf("unexpected step 1: %+v", r.Steps[1])
	}
}

func TestParseWatchRune(t *testing.T) {
	input := `
rune alert-on-error {
  watch stdin {
    on contains "ERROR" {
      run "echo triggered"
    }
  }
}`
	spec, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := spec.Runes[0]
	if r.Kind != model.KindWatch {
		t.Fatalf("expected KindWatch, got %s", r.Kind)
	}
	if len(r.Watches) != 1 {
		t.Fatalf("expected 1 watch block, got %d", len(r.Watches))
	}
	w := r.Watches[0]
	if w.Source != "stdin" {
		t.Fatalf("expected stdin source, got %s", w.Source)
	}
	if len(w.Triggers) != 1 {
		t.Fatalf("expected 1 trigger, got %d", len(w.Triggers))
	}
	if w.Triggers[0].Condition != "contains" || w.Triggers[0].Value != "ERROR" {
		t.Fatalf("unexpected trigger: %+v", w.Triggers[0])
	}
	if w.Triggers[0].Commands[0] != "echo triggered" {
		t.Fatalf("unexpected trigger command: %s", w.Triggers[0].Commands[0])
	}
}

func TestParseMultipleRunes(t *testing.T) {
	input := `
rune setup {
  step "init" {
    run "echo setup"
  }
}

rune teardown {
  step "clean" {
    run "echo clean"
  }
}`
	spec, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(spec.Runes) != 2 {
		t.Fatalf("expected 2 runes, got %d", len(spec.Runes))
	}
}

func TestParseRejectsUnknownKeyword(t *testing.T) {
	input := `
rune bad {
  frobnicate "something" {
    run "echo hi"
  }
}`
	_, err := Parse(input)
	if err == nil {
		t.Fatal("expected parse error for unknown keyword")
	}
}
