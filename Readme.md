# Runic

Runic is a minimal scripting and automation language built around **runes** — named, callable units of work.

Write a rune once. Invoke it anywhere. Plan before you execute. React to streams.

---

## Core Concepts

| Concept | Description |
|---|---|
| **rune** | A named automation unit. Can be an `action` (steps to execute) or a `watch` (stream reactor). |
| **step** | A named group of shell commands within an action rune. |
| **depends_on** | Declares that a step must wait for another to succeed first. |
| **watch** | A stream listener that reacts to line patterns from stdin or a file. |
| **on contains** | A trigger that fires when a watched line contains a substring. |

---

## Rune Types

### Action Rune

Defines ordered steps with optional dependencies. Steps run in dependency order. If a step fails, anything that depends on it is skipped.

```runic
rune deploy {
  description "Build, tag, and push the app image"

  step "test" {
    run "go test ./..."
  }

  step "build" {
    depends_on "test"
    run "docker build -t myapp:latest ."
  }

  step "push" {
    depends_on "build"
    run "docker push myapp:latest"
  }
}
```

### Watch Rune

Reads a line stream (stdin or file) and reacts to patterns. Each `on contains` block fires its commands when the condition matches.

```runic
rune log-monitor {
  description "React to log stream events"

  watch stdin {
    on contains "ERROR" {
      run "echo [ALERT] Error detected"
    }

    on contains "OOM" {
      run "echo [CRITICAL] Out of memory"
      run "systemctl restart myapp"
    }
  }
}
```

---

## CLI

```
runic <command> <file.runic> [rune-name]
```

| Command | Description |
|---|---|
| `list` | List all runes in a file |
| `plan` | Show what would run — no execution |
| `run` | Execute the rune's steps |
| `watch` | Start watching stdin or a file for events |

If the file contains only one rune, the `[rune-name]` argument is optional.

---

## Usage Examples

```bash
# List all runes defined in a file
runic list examples/deploy.runic

# Preview what would run, without executing
runic plan examples/deploy.runic

# Execute the rune
runic run examples/deploy.runic

# Execute a specific rune by name (when a file has multiple)
runic run examples/infra.runic homelab-update

# React to a log stream
tail -f /var/log/app.log | runic watch examples/watch-logs.runic
```

---

## Expected Output

### `plan`

```
Plan: deploy

  step: test
    $ go test ./...

  step: build
    $ docker build -t myapp:latest .

  step: push
    $ docker push myapp:latest
```

### `run`

```
step: test
  [OK  ] go test ./... (1.2s)

step: build
  [OK  ] docker build -t myapp:latest . (4.5s)

step: push
  [OK  ] docker push myapp:latest (2.1s)
```

---

## Structure

```
cmd/runic/main.go         CLI entrypoint (list/plan/run/watch)
internal/model/           Rune, Step, Watch, Trigger types
internal/parser/          Hand-written lexer + recursive descent parser
internal/executor/        Plan, Run, Watch engine
examples/
  deploy.runic            Action rune: build and push an image
  watch-logs.runic        Watch rune: react to log stream patterns
  homelab.runic           Action rune: pull images and restart services
```

---

## Run the Examples

```bash
# Install
go build -o runic ./cmd/runic

# Or run directly
go run ./cmd/runic plan examples/deploy.runic
go run ./cmd/runic run  examples/deploy.runic

# Watch mode (pipe any line stream)
echo -e "INFO starting\nERROR disk full\nINFO done" | go run ./cmd/runic watch examples/watch-logs.runic
```

---

## Tests

```bash
go test ./...
```
