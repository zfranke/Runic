package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"runic/internal/model"
)

func testServer(statusCode int, body string, headers map[string]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(statusCode)
		_, _ = w.Write([]byte(body))
	}))
}

func TestHTTPStatusPass(t *testing.T) {
	srv := testServer(http.StatusOK, "", nil)
	defer srv.Close()

	result := NewChecker().Execute(context.Background(), "svc", model.Check{
		Type:   model.CheckHTTP,
		Target: srv.URL,
		Expectation: model.Expectation{
			ExpectedStatus: http.StatusOK,
		},
	})
	if !result.Pass {
		t.Fatalf("expected pass, got %+v", result)
	}
}

func TestHTTPStatusFail(t *testing.T) {
	srv := testServer(http.StatusServiceUnavailable, "", nil)
	defer srv.Close()

	result := NewChecker().Execute(context.Background(), "svc", model.Check{
		Type:   model.CheckHTTP,
		Target: srv.URL,
		Expectation: model.Expectation{
			ExpectedStatus: http.StatusOK,
		},
	})
	if result.Pass {
		t.Fatalf("expected fail for status mismatch")
	}
	if !strings.Contains(result.Message, "status=") {
		t.Fatalf("unexpected message: %q", result.Message)
	}
}

func TestHTTPBodyContainsPass(t *testing.T) {
	srv := testServer(http.StatusOK, `{"status":"ok"}`, nil)
	defer srv.Close()

	result := NewChecker().Execute(context.Background(), "svc", model.Check{
		Type:   model.CheckHTTP,
		Target: srv.URL,
		Expectation: model.Expectation{
			BodyContains: "ok",
		},
	})
	if !result.Pass {
		t.Fatalf("expected pass for body match, got %+v", result)
	}
}

func TestHTTPBodyContainsFail(t *testing.T) {
	srv := testServer(http.StatusOK, `{"status":"degraded"}`, nil)
	defer srv.Close()

	result := NewChecker().Execute(context.Background(), "svc", model.Check{
		Type:   model.CheckHTTP,
		Target: srv.URL,
		Expectation: model.Expectation{
			BodyContains: "ok",
		},
	})
	if result.Pass {
		t.Fatalf("expected fail for body mismatch")
	}
}

func TestHTTPHeaderContainsPass(t *testing.T) {
	srv := testServer(http.StatusOK, "", map[string]string{"Content-Type": "application/json; charset=utf-8"})
	defer srv.Close()

	result := NewChecker().Execute(context.Background(), "svc", model.Check{
		Type:   model.CheckHTTP,
		Target: srv.URL,
		Expectation: model.Expectation{
			HeaderName:     "Content-Type",
			HeaderContains: "application/json",
		},
	})
	if !result.Pass {
		t.Fatalf("expected pass for header match, got %+v", result)
	}
}

func TestHTTPHeaderContainsFail(t *testing.T) {
	srv := testServer(http.StatusOK, "", map[string]string{"Content-Type": "text/html"})
	defer srv.Close()

	result := NewChecker().Execute(context.Background(), "svc", model.Check{
		Type:   model.CheckHTTP,
		Target: srv.URL,
		Expectation: model.Expectation{
			HeaderName:     "Content-Type",
			HeaderContains: "application/json",
		},
	})
	if result.Pass {
		t.Fatalf("expected fail for header mismatch")
	}
}
