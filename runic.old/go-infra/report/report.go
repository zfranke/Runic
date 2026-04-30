package report

import (
	"fmt"
	"strings"

	"runic/internal/model"
)

type Summary struct {
	Passed int
	Failed int
}

func Build(results []model.Result) (string, Summary) {
	var b strings.Builder
	b.WriteString("Runic drift report\n\n")

	byService := groupByService(results)
	for _, serviceName := range serviceOrder(results) {
		b.WriteString(fmt.Sprintf("service: %s\n", serviceName))
		for _, result := range byService[serviceName] {
			status := "PASS"
			if !result.Pass {
				status = "FAIL"
			}
			if result.Message != "" {
				b.WriteString(fmt.Sprintf("  %s %s: %s %s\n", result.Check.Type, result.Check.Target, status, result.Message))
			} else {
				b.WriteString(fmt.Sprintf("  %s %s: %s\n", result.Check.Type, result.Check.Target, status))
			}
		}
		b.WriteString("\n")
	}

	summary := Summary{}
	for _, result := range results {
		if result.Pass {
			summary.Passed++
		} else {
			summary.Failed++
		}
	}

	b.WriteString("Summary:\n")
	b.WriteString(fmt.Sprintf("  %d passed\n", summary.Passed))
	b.WriteString(fmt.Sprintf("  %d failed\n", summary.Failed))

	return b.String(), summary
}

func groupByService(results []model.Result) map[string][]model.Result {
	m := make(map[string][]model.Result)
	for _, result := range results {
		m[result.Service] = append(m[result.Service], result)
	}
	return m
}

func serviceOrder(results []model.Result) []string {
	seen := make(map[string]bool)
	var order []string
	for _, result := range results {
		if seen[result.Service] {
			continue
		}
		seen[result.Service] = true
		order = append(order, result.Service)
	}
	return order
}
