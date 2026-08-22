package report

import (
	"fmt"
	"io"
	"sort"

	"oee-analyzer/internal/metrics"
)

// GroupedReport holds records grouped by a category (shift, line, etc.).
type GroupedReport struct {
	Groups map[string]*Report
}

// BuildGrouped creates a grouped report from tagged records.
func BuildGrouped(groups map[string][]metrics.Record) *GroupedReport {
	gr := &GroupedReport{Groups: make(map[string]*Report, len(groups))}
	for name, records := range groups {
		gr.Groups[name] = Build(records)
	}
	return gr
}

// RenderGroupedText outputs a grouped report in text format.
func (gr *GroupedReport) RenderGroupedText(w io.Writer) {
	keys := make([]string, 0, len(gr.Groups))
	for k := range gr.Groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, name := range keys {
		rep := gr.Groups[name]
		fmt.Fprintf(w, "=== %s ===\n", name)
		rep.RenderText(w)
		fmt.Fprintln(w)
	}
}

// BestGroup returns the group name with highest average OEE.
func (gr *GroupedReport) BestGroup() string {
	best := ""
	bestOEE := 0.0
	for name, rep := range gr.Groups {
		avg := rep.AverageOEE()
		if avg > bestOEE {
			bestOEE = avg
			best = name
		}
	}
	return best
}

// WorstGroup returns the group name with lowest average OEE.
func (gr *GroupedReport) WorstGroup() string {
	worst := ""
	worstOEE := 2.0
	for name, rep := range gr.Groups {
		avg := rep.AverageOEE()
		if avg < worstOEE {
			worstOEE = avg
			worst = name
		}
	}
	return worst
}

// GroupCount returns the number of groups.
func (gr *GroupedReport) GroupCount() int {
	return len(gr.Groups)
}

// TotalRecords returns total records across all groups.
func (gr *GroupedReport) TotalRecords() int {
	total := 0
	for _, rep := range gr.Groups {
		total += len(rep.Records)
	}
	return total
}

// Ranking returns group names sorted by average OEE (descending).
func (gr *GroupedReport) Ranking() []string {
	type scored struct {
		name string
		oee  float64
	}
	var items []scored
	for name, rep := range gr.Groups {
		items = append(items, scored{name, rep.AverageOEE()})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].oee > items[j].oee
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.name
	}
	return out
}
