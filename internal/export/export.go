// Package export provides multi-format output for OEE analysis results:
// CSV, Markdown tables, and summary text formats.
package export

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"oee-analyzer/internal/metrics"
)

// WriteCSV exports records and their OEE values as CSV.
func WriteCSV(w io.Writer, records []metrics.Record) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"planned", "downtime", "ideal_cycle", "total", "good", "availability", "performance", "quality", "oee"})
	for _, r := range records {
		cw.Write([]string{
			fmt.Sprintf("%.1f", r.PlannedTime),
			fmt.Sprintf("%.1f", r.Downtime),
			fmt.Sprintf("%.3f", r.IdealCycle),
			fmt.Sprintf("%d", r.TotalCount),
			fmt.Sprintf("%d", r.GoodCount),
			fmt.Sprintf("%.4f", r.Availability()),
			fmt.Sprintf("%.4f", r.Performance()),
			fmt.Sprintf("%.4f", r.Quality()),
			fmt.Sprintf("%.4f", r.OEE()),
		})
	}
	cw.Flush()
	return cw.Error()
}

// WriteMarkdown exports records as a Markdown table.
func WriteMarkdown(w io.Writer, records []metrics.Record) error {
	fmt.Fprintln(w, "| # | Planned | Down | Cycle | Total | Good | A | P | Q | OEE |")
	fmt.Fprintln(w, "|---|---------|------|-------|-------|------|---|---|---|-----|")
	for i, r := range records {
		fmt.Fprintf(w, "| %d | %.0f | %.0f | %.3f | %d | %d | %.1f%% | %.1f%% | %.1f%% | %.1f%% |\n",
			i+1, r.PlannedTime, r.Downtime, r.IdealCycle, r.TotalCount, r.GoodCount,
			r.Availability()*100, r.Performance()*100, r.Quality()*100, r.OEE()*100)
	}
	return nil
}

// WriteSummaryText writes a concise multi-line summary.
func WriteSummaryText(w io.Writer, records []metrics.Record) error {
	if len(records) == 0 {
		fmt.Fprintln(w, "no records")
		return nil
	}
	var sumOEE, sumA, sumP, sumQ float64
	var minOEE, maxOEE float64
	minOEE = 2.0
	for _, r := range records {
		oee := r.OEE()
		sumOEE += oee
		sumA += r.Availability()
		sumP += r.Performance()
		sumQ += r.Quality()
		if oee < minOEE {
			minOEE = oee
		}
		if oee > maxOEE {
			maxOEE = oee
		}
	}
	n := float64(len(records))
	fmt.Fprintf(w, "Records: %d\n", len(records))
	fmt.Fprintf(w, "OEE: avg=%.1f%% min=%.1f%% max=%.1f%%\n", sumOEE/n*100, minOEE*100, maxOEE*100)
	fmt.Fprintf(w, "Availability: avg=%.1f%%\n", sumA/n*100)
	fmt.Fprintf(w, "Performance: avg=%.1f%%\n", sumP/n*100)
	fmt.Fprintf(w, "Quality: avg=%.1f%%\n", sumQ/n*100)
	return nil
}

// FormatOEEBar returns a text-based bar chart for a single OEE value.
func FormatOEEBar(oee float64, width int) string {
	filled := int(oee * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}
