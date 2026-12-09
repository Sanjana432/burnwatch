package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestReplayFileShowsGapAndExcludesEnd(t *testing.T) {
	var out bytes.Buffer
	if err := replay([]string{"-trace", "examples/gapped.csv", "-end", "2026-01-05T12:00:00Z"}, &out); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Table struct{ Rows [][]any }
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	first := report.Table.Rows[0]
	if first[1] != float64(4) || first[2] != float64(1500) || first[4] != nil {
		t.Fatalf("unexpected response %s", out.Bytes())
	}
}

func TestTraceRejectsDuplicateInstantsAndImpossibleCounts(t *testing.T) {
	for _, rows := range []string{
		"2026-01-05T11:59:00Z,10,0\n2026-01-05T17:29:00+05:30,10,1\n",
		"2026-01-05T11:59:00Z,10,11\n",
		"2026-01-05T11:59:09Z,10,1\n",
	} {
		if _, err := parseTrace(strings.NewReader("minute,requests,failures\n" + rows)); err == nil {
			t.Fatal("invalid rows accepted", rows)
		}
	}
}
