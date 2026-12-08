package main

import (
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	for _, caseData := range []struct{ mode, fast, slow string }{
		{"fault", "Page", "Below threshold"}, {"spike", "Below threshold", "Below threshold"},
		{"missing", "Insufficient data", "Insufficient data"}, {"quiet", "Below threshold", "Below threshold"},
	} {
		t.Run(caseData.mode, func(t *testing.T) {
			data, err := fixture(caseData.mode, replayEnd)
			if err != nil {
				t.Fatal(err)
			}
			fast := decision(measure(data, replayEnd, 5, 9990), measure(data, replayEnd, 60, 9990), 14.4)
			slow := decision(measure(data, replayEnd, 30, 9990), measure(data, replayEnd, 360, 9990), 6)
			if fast != caseData.fast || slow != caseData.slow {
				t.Fatalf("got %s, %s", fast, slow)
			}
		})
	}
}

func TestWindowUsesRequestWeightedRateAndExcludesEnd(t *testing.T) {
	data := []bucket{{replayEnd.Add(-2 * time.Minute), 10, 10}, {replayEnd.Add(-time.Minute), 990, 0}, {replayEnd, 10, 10}}
	result := measure(data, replayEnd, 2, 9900)
	if !result.usable || result.failures != 10 || math.Abs(result.rate-1) > 1e-12 {
		t.Fatalf("%+v", result)
	}
	if measure([]bucket{{replayEnd.Add(-time.Minute), 0, 0}}, replayEnd, 1, 9900).usable {
		t.Fatal("request-free window should be unusable")
	}
}

func TestEndpoint(t *testing.T) {
	for _, c := range []struct {
		url, body string
		status    int
	}{
		{"/api/run?objective=9990&scenario=fault", "Page", 200},
		{"/api/run?objective=10000&scenario=fault", "error", 400},
		{"/api/run?objective=9990&scenario=x", "error", 400},
	} {
		res := httptest.NewRecorder()
		handler(res, httptest.NewRequest("GET", c.url, nil))
		if res.Code != c.status || !strings.Contains(res.Body.String(), c.body) {
			t.Fatalf("%s: %d %s", c.url, res.Code, res.Body.String())
		}
	}
}
