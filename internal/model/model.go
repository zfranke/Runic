package model

// RuneKind distinguishes an action rune (sequential steps) from a watch rune (stream reactor).
type RuneKind string

const (
	KindAction RuneKind = "action"
	KindWatch  RuneKind = "watch"
)

// Spec is the top-level structure parsed from a .runic file.
type Spec struct {
	Runes []Rune
}

// Rune is a named, callable automation unit.
type Rune struct {
	Name        string
	Description string
	Kind        RuneKind
	Steps       []Step  // populated for KindAction
	Watches     []Watch // populated for KindWatch
}

// Step is a named unit of work within an action rune.
type Step struct {
	Name      string
	Commands  []string
	DependsOn []string
}

// Watch declares a stream source and the triggers to react to.
type Watch struct {
	Source   string    // "stdin" or "file:<path>"
	Triggers []Trigger
}

// Trigger is a condition+reaction pair inside a watch block.
type Trigger struct {
	Condition string // currently: "contains"
	Value     string
	Commands  []string
}
