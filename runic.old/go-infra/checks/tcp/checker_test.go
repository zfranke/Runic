package tcp

import (
	"context"
	"errors"
	"net"
	"testing"

	"runic/internal/model"
)

type fakeDialer struct {
	err error
}

func (f fakeDialer) DialContext(_ context.Context, _, _ string) (net.Conn, error) {
	if f.err != nil {
		return nil, f.err
	}
	// return a loopback connection to avoid needing a real server
	srv, cli := net.Pipe()
	srv.Close()
	return cli, nil
}

func tcpCheck() model.Check {
	return model.Check{
		Type:        model.CheckTCP,
		Target:      "localhost:9999",
		Expectation: model.Expectation{MustBeOpen: true},
	}
}

func TestTCPCheckerPass(t *testing.T) {
	result := Checker{Dialer: fakeDialer{}}.Execute(context.Background(), "svc", tcpCheck())
	if !result.Pass {
		t.Fatalf("expected pass, got %+v", result)
	}
}

func TestTCPCheckerFail(t *testing.T) {
	result := Checker{Dialer: fakeDialer{err: errors.New("connection refused")}}.Execute(context.Background(), "svc", tcpCheck())
	if result.Pass {
		t.Fatalf("expected fail when port closed")
	}
}
