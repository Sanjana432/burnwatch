package main

import (
	"fmt"
	"math"
	"time"
)

type bucket struct {
	minute   time.Time
	requests int64
	failures int64
}

type window struct {
	minutes            int
	requests, failures int64
	present            int
	rate               float64
	usable             bool
}

func measure(data []bucket, end time.Time, duration int, objective int) window {
	result := window{minutes: duration}
	start := end.Add(-time.Duration(duration) * time.Minute)
	for _, point := range data {
		if !point.minute.Before(start) && point.minute.Before(end) {
			result.requests += point.requests
			result.failures += point.failures
			result.present++
		}
	}
	result.usable = result.present == duration && result.requests > 0
	if result.usable {
		result.rate = (float64(result.failures) * 10000) / (float64(result.requests) * float64(10000-objective))
	}
	return result
}

func decision(short, long window, threshold float64) string {
	if !short.usable || !long.usable {
		return "Insufficient data"
	}
	if short.rate >= threshold && long.rate >= threshold {
		return "Page"
	}
	return "Below threshold"
}

func fixture(mode string, end time.Time) ([]bucket, error) {
	if mode != "fault" && mode != "spike" && mode != "missing" && mode != "quiet" {
		return nil, fmt.Errorf("unknown traffic scenario")
	}
	data := make([]bucket, 0, 360)
	for before := 360; before >= 1; before-- {
		if mode == "missing" && before == 4 {
			continue
		}
		requests := int64(1000)
		failures := int64(1)
		if (mode == "fault" || mode == "missing") && before <= 45 {
			failures = 22
		}
		if mode == "spike" && before == 1 {
			requests, failures = 250, 250
		}
		data = append(data, bucket{end.Add(-time.Duration(before) * time.Minute), requests, failures})
	}
	return data, nil
}

type metric [2]any
type point struct {
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Detail string  `json:"detail"`
}

func summarize(data []bucket, end time.Time, objective int) map[string]any {
	fastShort, fastLong := measure(data, end, 5, objective), measure(data, end, 60, objective)
	slowShort, slowLong := measure(data, end, 30, objective), measure(data, end, 360, objective)
	fast, slow := decision(fastShort, fastLong, 14.4), decision(slowShort, slowLong, 6)
	rows := make([][]any, 0, 4)
	points := make([]point, 0, 4)
	for _, sample := range []window{fastShort, fastLong, slowShort, slowLong} {
		label := fmt.Sprintf("%d min", sample.minutes)
		var observed any
		if sample.usable {
			rounded := math.Round(sample.rate*100) / 100
			observed = rounded
			points = append(points, point{label, rounded, fmt.Sprintf("%s · %d failures across %d requests · %.2f× budget", label, sample.failures, sample.requests, sample.rate)})
		}
		rows = append(rows, []any{label, sample.present, sample.requests, sample.failures, observed})
	}
	return map[string]any{
		"summary": "Replay ending " + end.Format(time.RFC3339) + ". Alert rules require both windows to cross their threshold.",
		"metrics": []metric{{"Fast rule · 14.4×", fast}, {"Slow rule · 6×", slow}, {"Success objective", fmt.Sprintf("%.2f%%", float64(objective)/100)}},
		"chart":   map[string]any{"title": "Observed budget burn by window (×)", "points": points},
		"table":   map[string]any{"title": "Window evidence", "columns": []string{"Window", "Minutes received", "Requests", "Failures", "Burn rate (×)"}, "rows": rows},
	}
}
