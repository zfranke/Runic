package dns

import (
	"context"
	"errors"
	"strings"
	"testing"

	"runic/internal/model"
)

type fakeResolver struct {
	addrs []string
	err   error
}

func (f fakeResolver) LookupHost(_ context.Context, _ string) ([]string, error) {
	return f.addrs, f.err
}

func dnsCheck() model.Check {
	return model.Check{
		Type:        model.CheckDNS,
		Target:      "example.com",
		Expectation: model.Expectation{MustResolve: true},
	}
}

func TestDNSCheckerPass(t *testing.T) {
	r := fakeResolver{addrs: []string{"93.184.216.34"}}
	result := Checker{Resolver: r}.Execute(context.Background(), "svc", dnsCheck())
	if !result.Pass {
		t.Fatalf("expected pass, got %+v", result)
	}
	if !strings.Contains(result.Message, "93.184.216.34") {
		t.Fatalf("expected IP in message, got %q", result.Message)
	}
}

func TestDNSCheckerFail(t *testing.T) {
	r := fakeResolver{err: errors.New("no such host")}
	result := Checker{Resolver: r}.Execute(context.Background(), "svc", dnsCheck())
	if result.Pass {
		t.Fatalf("expected fail when DNS lookup errors")
	}
}
