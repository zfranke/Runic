package http

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"runic/internal/model"
)

type Checker struct {
	Client *http.Client
}

func NewChecker() Checker {
	return Checker{
		Client: &http.Client{Timeout: 5 * time.Second},
	}
}

func (c Checker) Type() model.CheckType {
	return model.CheckHTTP
}

func (c Checker) Execute(ctx context.Context, serviceName string, check model.Check) model.Result {
	client := c.Client
	if check.Expectation.SkipTLS {
		// #nosec G402 -- skip_tls is explicitly opt-in for trusted internal networks
		client = &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, check.Target, nil)
	if err != nil {
		return model.Result{Service: serviceName, Check: check, Pass: false, Message: err.Error()}
	}

	resp, err := client.Do(req)
	if err != nil {
		return model.Result{Service: serviceName, Check: check, Pass: false, Message: err.Error()}
	}
	defer resp.Body.Close()

	elapsedMs := time.Since(start).Milliseconds()
	body, _ := io.ReadAll(resp.Body)

	var issues []string

	if check.Expectation.ExpectedStatus != 0 && resp.StatusCode != check.Expectation.ExpectedStatus {
		issues = append(issues, fmt.Sprintf("status=%d expected=%d", resp.StatusCode, check.Expectation.ExpectedStatus))
	}

	if check.Expectation.MaxResponseTimeMs > 0 && elapsedMs > int64(check.Expectation.MaxResponseTimeMs) {
		issues = append(issues, fmt.Sprintf("response_time=%dms exceeds %dms", elapsedMs, check.Expectation.MaxResponseTimeMs))
	}

	if check.Expectation.HeaderName != "" {
		val := resp.Header.Get(check.Expectation.HeaderName)
		if !strings.Contains(val, check.Expectation.HeaderContains) {
			issues = append(issues, fmt.Sprintf("header %s=%q does not contain %q", check.Expectation.HeaderName, val, check.Expectation.HeaderContains))
		}
	}

	if check.Expectation.BodyContains != "" && !strings.Contains(string(body), check.Expectation.BodyContains) {
		issues = append(issues, fmt.Sprintf("body does not contain %q", check.Expectation.BodyContains))
	}

	pass := len(issues) == 0
	msg := fmt.Sprintf("status=%d time=%dms", resp.StatusCode, elapsedMs)
	if !pass {
		msg = strings.Join(issues, "; ")
	}
	return model.Result{Service: serviceName, Check: check, Pass: pass, Message: msg}
}
