package report

import (
	"fmt"
	"io"
	"sort"

	"oee-analyzer/internal/metrics"
)

type GroupedReport struct {
	Groups map[string]*Report
}

func BuildGrouped(groups map[string][]metrics.Record) *GroupedReport {
	gr := &GroupedReport{Groups: make(map[string]*Report, len(groups))}
	for name, records := range groups {
		gr.Groups[name] = Build(records)
	}
	return gr
}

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

func (gr *GroupedReport) GroupCount() int {
	return len(gr.Groups)
}

func (gr *GroupedReport) TotalRecords() int {
	total := 0
	for _, rep := range gr.Groups {
		total += len(rep.Records)
	}
	return total
}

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
