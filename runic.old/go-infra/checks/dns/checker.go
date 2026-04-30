package dns

import (
	"context"
	"fmt"
	"net"
	"strings"

	"runic/internal/model"
)

// Resolver allows injecting a fake resolver for tests.
type Resolver interface {
	LookupHost(ctx context.Context, host string) ([]string, error)
}

type defaultResolver struct{}

func (r defaultResolver) LookupHost(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}

type Checker struct {
	Resolver Resolver
}

func NewChecker() Checker {
	return Checker{Resolver: defaultResolver{}}
}

func (c Checker) Type() model.CheckType {
	return model.CheckDNS
}

func (c Checker) Execute(ctx context.Context, serviceName string, check model.Check) model.Result {
	resolver := c.Resolver
	if resolver == nil {
		resolver = defaultResolver{}
	}

	addrs, err := resolver.LookupHost(ctx, check.Target)
	if err != nil {
		return model.Result{Service: serviceName, Check: check, Pass: false, Message: err.Error()}
	}

	pass := !check.Expectation.MustResolve || len(addrs) > 0
	shown := addrs
	if len(shown) > 3 {
		shown = shown[:3]
	}
	msg := fmt.Sprintf("resolved to %s", strings.Join(shown, ", "))
	return model.Result{Service: serviceName, Check: check, Pass: pass, Message: msg}
}
