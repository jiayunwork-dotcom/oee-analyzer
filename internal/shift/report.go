package shift

import (
	"fmt"
	"io"
	"strings"
)

// WriteShiftReport outputs shift analysis results as formatted text.
func WriteShiftReport(w io.Writer, summaries []ShiftSummary) {
	fmt.Fprintln(w, "=== Shift Analysis ===")
	for _, s := range summaries {
		fmt.Fprintf(w, "  %s\n", s.FormatSummary())
	}
	if len(summaries) >= 2 {
		gap := ShiftGap(summaries)
		fmt.Fprintf(w, "  Gap (best-worst): %.1f%%\n", gap*100)
	}
}

// ShiftCompare returns a comparison string between two shifts.
func ShiftCompare(a, b ShiftSummary) string {
	delta := a.AvgOEE - b.AvgOEE
	dir := "higher"
	if delta < 0 {
		dir = "lower"
		delta = -delta
	}
	return fmt.Sprintf("%s is %.1f%% %s than %s", a.Shift, delta*100, dir, b.Shift)
}

// QualityByShift returns quality rate for each shift.
func QualityByShift(summaries []ShiftSummary) map[ShiftType]float64 {
	result := map[ShiftType]float64{}
	for _, s := range summaries {
		result[s.Shift] = s.AvgQ
	}
	return result
}

// ShiftRanking returns shift names sorted by OEE (best first).
func ShiftRanking(summaries []ShiftSummary) []ShiftType {
	out := make([]ShiftType, len(summaries))
	for i, s := range summaries {
		out[i] = s.Shift
	}
	return out
}

// TotalProduction returns sum of good units across all shifts.
func TotalProduction(summaries []ShiftSummary) int {
	total := 0
	for _, s := range summaries {
		total += s.TotalGood
	}
	return total
}

// FormatComparisonTable outputs a comparison table of all shifts.
func FormatComparisonTable(summaries []ShiftSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-12s %6s %6s %6s %6s %6s\n", "Shift", "OEE", "A", "P", "Q", "Good")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("-", 50))
	for _, s := range summaries {
		fmt.Fprintf(&b, "%-12s %5.1f%% %5.1f%% %5.1f%% %5.1f%% %6d\n",
			s.Shift, s.AvgOEE*100, s.AvgA*100, s.AvgP*100, s.AvgQ*100, s.TotalGood)
	}
	return b.String()
}
