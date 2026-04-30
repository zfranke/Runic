package tcp

import (
	"context"
	"fmt"
	"net"
	"time"

	"runic/internal/model"
)

// Dialer allows injecting a fake connection for tests.
type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

type defaultDialer struct {
	timeout time.Duration
}

func (d defaultDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: d.timeout}
	return dialer.DialContext(ctx, network, address)
}

type Checker struct {
	Dialer  Dialer
	Timeout time.Duration
}

func NewChecker() Checker {
	return Checker{Timeout: 5 * time.Second}
}

func (c Checker) Type() model.CheckType {
	return model.CheckTCP
}

func (c Checker) Execute(ctx context.Context, serviceName string, check model.Check) model.Result {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	dialer := c.Dialer
	if dialer == nil {
		dialer = defaultDialer{timeout: timeout}
	}

	conn, err := dialer.DialContext(ctx, "tcp", check.Target)
	if err != nil {
		return model.Result{Service: serviceName, Check: check, Pass: false, Message: err.Error()}
	}
	conn.Close()

	pass := !check.Expectation.MustBeOpen || true
	msg := fmt.Sprintf("open (%s)", check.Target)
	return model.Result{Service: serviceName, Check: check, Pass: pass, Message: msg}
}
