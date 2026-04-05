// Package stats parses RTK gain JSON output and renders terminal reports.
package stats

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ANSI colour codes.
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	cyan   = "\033[36m"
	dim    = "\033[2m"
)

// RTKStats is the top-level structure returned by `rtk gain --all --format json`.
type RTKStats struct {
	Summary RTKSummary   `json:"summary"`
	Daily   []RTKDaily   `json:"daily"`
	Weekly  []RTKWeekly  `json:"weekly"`
	Monthly []RTKMonthly `json:"monthly"`
}

// RTKSummary holds aggregate statistics.
type RTKSummary struct {
	TotalCommands int     `json:"total_commands"`
	TotalInput    int     `json:"total_input"`
	TotalOutput   int     `json:"total_output"`
	TotalSaved    int     `json:"total_saved"`
	AvgSavingsPct float64 `json:"avg_savings_pct"`
}

// RTKDaily holds per-day statistics.
type RTKDaily struct {
	Date         string  `json:"date"`
	Commands     int     `json:"commands"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	SavedTokens  int     `json:"saved_tokens"`
	SavingsPct   float64 `json:"savings_pct"`
}

// RTKWeekly holds per-week statistics.
type RTKWeekly struct {
	WeekStart    string  `json:"week_start"`
	WeekEnd      string  `json:"week_end"`
	Commands     int     `json:"commands"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	SavedTokens  int     `json:"saved_tokens"`
	SavingsPct   float64 `json:"savings_pct"`
}

// RTKMonthly holds per-month statistics.
type RTKMonthly struct {
	Month        string  `json:"month"`
	Commands     int     `json:"commands"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	SavedTokens  int     `json:"saved_tokens"`
	SavingsPct   float64 `json:"savings_pct"`
}

// Parse decodes raw JSON from `rtk gain --all --format json`.
func Parse(data []byte) (RTKStats, error) {
	var s RTKStats
	if err := json.Unmarshal(data, &s); err != nil {
		return RTKStats{}, fmt.Errorf("parsing rtk output: %w", err)
	}
	return s, nil
}

// PrintSummary renders the top-level summary block.
func PrintSummary(s RTKStats) {
	fmt.Println()
	fmt.Printf("  %spowercode stats — RTK token savings%s\n", bold, reset)
	fmt.Printf("  %s%s%s\n", dim, strings.Repeat("─", 52), reset)
	fmt.Println()
	fmt.Printf("  %ssummary%s\n", bold, reset)
	fmt.Printf("  %-22s %s\n", "total commands", fmtInt(s.Summary.TotalCommands))
	fmt.Printf("  %-22s %s   %s%.1f%%%s\n",
		"tokens saved",
		fmtInt(s.Summary.TotalSaved),
		savingsColour(s.Summary.AvgSavingsPct), s.Summary.AvgSavingsPct, reset,
	)
	fmt.Printf("  %-22s %s\n", "tokens processed", fmtInt(s.Summary.TotalInput))
}

// PrintDaily renders a bar chart of daily data, keeping the last `since` days.
func PrintDaily(rows []RTKDaily, since int) {
	if since > 0 && len(rows) > since {
		rows = rows[len(rows)-since:]
	}
	fmt.Println()
	label := "daily"
	if since > 0 {
		label = fmt.Sprintf("daily (last %d days)", since)
	}
	fmt.Printf("  %s%s%s\n", bold, label, reset)
	fmt.Printf("  %s%s%s\n", dim, strings.Repeat("─", 52), reset)

	maxPct := 0.0
	for _, r := range rows {
		if r.SavingsPct > maxPct {
			maxPct = r.SavingsPct
		}
	}
	if maxPct == 0 {
		maxPct = 100
	}

	for _, r := range rows {
		bar := renderBar(r.SavingsPct, maxPct, 24)
		col := savingsColour(r.SavingsPct)
		fmt.Printf("  %s  %4d cmds  %s%s%s  %s%5.1f%%%s  %s saved\n",
			r.Date,
			r.Commands,
			col, bar, reset,
			col, r.SavingsPct, reset,
			fmtInt(r.SavedTokens),
		)
	}
}

// PrintWeekly renders a weekly breakdown table.
func PrintWeekly(rows []RTKWeekly) {
	fmt.Println()
	fmt.Printf("  %sweekly%s\n", bold, reset)
	fmt.Printf("  %s%s%s\n", dim, strings.Repeat("─", 52), reset)
	for _, r := range rows {
		col := savingsColour(r.SavingsPct)
		fmt.Printf("  %s → %s  %4d cmds  %s%5.1f%%%s  %s saved\n",
			r.WeekStart, r.WeekEnd,
			r.Commands,
			col, r.SavingsPct, reset,
			fmtInt(r.SavedTokens),
		)
	}
}

// PrintMonthly renders a monthly breakdown table.
func PrintMonthly(rows []RTKMonthly) {
	fmt.Println()
	fmt.Printf("  %smonthly%s\n", bold, reset)
	fmt.Printf("  %s%s%s\n", dim, strings.Repeat("─", 52), reset)
	for _, r := range rows {
		col := savingsColour(r.SavingsPct)
		fmt.Printf("  %s  %4d cmds  %s%5.1f%%%s  %s saved\n",
			r.Month,
			r.Commands,
			col, r.SavingsPct, reset,
			fmtInt(r.SavedTokens),
		)
	}
}

// renderBar builds a 24-char Unicode block bar scaled to maxPct.
func renderBar(pct, maxPct float64, width int) string {
	filled := int(pct / maxPct * float64(width))
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

// savingsColour returns an ANSI colour code based on savings percentage.
func savingsColour(pct float64) string {
	switch {
	case pct >= 80:
		return green
	case pct >= 50:
		return yellow
	default:
		return red
	}
}

// fmtInt formats an integer with thousands separators.
func fmtInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if n < 1000 {
		return s
	}
	var b strings.Builder
	start := len(s) % 3
	if start > 0 {
		b.WriteString(s[:start])
	}
	for i := start; i < len(s); i += 3 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
