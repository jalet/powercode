package stats

import (
	"strings"
	"testing"
)

var sampleJSON = []byte(`{
  "summary": {
    "total_commands": 196,
    "total_input": 1276098,
    "total_output": 59244,
    "total_saved": 1220217,
    "avg_savings_pct": 95.62
  },
  "daily": [
    {"date":"2026-04-01","commands":10,"input_tokens":50000,"output_tokens":5000,"saved_tokens":45000,"savings_pct":90.0},
    {"date":"2026-04-02","commands":42,"input_tokens":380894,"output_tokens":26744,"saved_tokens":355779,"savings_pct":93.41},
    {"date":"2026-04-03","commands":89,"input_tokens":500000,"output_tokens":10000,"saved_tokens":490000,"savings_pct":98.0}
  ],
  "weekly": [
    {"week_start":"2026-03-28","week_end":"2026-04-03","commands":196,"input_tokens":1276098,"output_tokens":59244,"saved_tokens":1220217,"savings_pct":95.62}
  ],
  "monthly": [
    {"month":"2026-04","commands":196,"input_tokens":1276098,"output_tokens":59244,"saved_tokens":1220217,"savings_pct":95.62}
  ]
}`)

func TestParse(t *testing.T) {
	s, err := Parse(sampleJSON)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if s.Summary.TotalCommands != 196 {
		t.Errorf("TotalCommands = %d, want 196", s.Summary.TotalCommands)
	}
	if s.Summary.TotalSaved != 1220217 {
		t.Errorf("TotalSaved = %d, want 1220217", s.Summary.TotalSaved)
	}
	if len(s.Daily) != 3 {
		t.Errorf("len(Daily) = %d, want 3", len(s.Daily))
	}
	if len(s.Weekly) != 1 {
		t.Errorf("len(Weekly) = %d, want 1", len(s.Weekly))
	}
	if len(s.Monthly) != 1 {
		t.Errorf("len(Monthly) = %d, want 1", len(s.Monthly))
	}
}

func TestParseInvalid(t *testing.T) {
	_, err := Parse([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestFmtInt(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1,000"},
		{1220217, "1,220,217"},
		{59244, "59,244"},
	}
	for _, c := range cases {
		got := fmtInt(c.n)
		if got != c.want {
			t.Errorf("fmtInt(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestRenderBar(t *testing.T) {
	bar := renderBar(50, 100, 10)
	if len([]rune(bar)) != 10 {
		t.Errorf("bar width = %d, want 10", len([]rune(bar)))
	}
	if !strings.HasPrefix(bar, "█████") {
		t.Errorf("expected 5 filled blocks, got %q", bar)
	}

	full := renderBar(100, 100, 8)
	if full != "████████" {
		t.Errorf("full bar = %q, want 8 filled blocks", full)
	}

	empty := renderBar(0, 100, 8)
	if empty != "░░░░░░░░" {
		t.Errorf("empty bar = %q, want 8 empty blocks", empty)
	}
}

func TestPrintDailySince(t *testing.T) {
	s, _ := Parse(sampleJSON)
	// since=2 should keep only last 2 of 3 rows — no panic
	PrintDaily(s.Daily, 2)
	// since=0 keeps all
	PrintDaily(s.Daily, 0)
}

func TestSavingsColour(t *testing.T) {
	if savingsColour(90) != green {
		t.Error("expected green for 90%")
	}
	if savingsColour(60) != yellow {
		t.Error("expected yellow for 60%")
	}
	if savingsColour(30) != red {
		t.Error("expected red for 30%")
	}
}
