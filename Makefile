.PHONY: test run

test:
	go test ./...

run:
	go run ./cmd/runic examples/homelab.runic
