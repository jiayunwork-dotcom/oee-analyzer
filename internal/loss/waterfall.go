package loss

import (
	"fmt"
	"strings"

	"oee-analyzer/internal/metrics"
)

// WaterfallItem represents one step in the OEE waterfall chart.
type WaterfallItem struct {
	Label string
	Value float64
	Type  string // "base", "loss", "result"
}

// BuildWaterfall constructs a waterfall showing how theoretical capacity
// reduces to actual good output through each loss category.
func BuildWaterfall(r metrics.Record) []WaterfallItem {
	if r.IdealCycle <= 0 {
		return nil
	}
	theoretical := r.PlannedTime / r.IdealCycle
	availLoss := r.Downtime / r.IdealCycle
	runTime := r.RunTime()
	var perfLoss float64
	if runTime > 0 {
		perfLoss = runTime/r.IdealCycle - float64(r.TotalCount)
		if perfLoss < 0 {
			perfLoss = 0
		}
	}
	qualLoss := float64(r.TotalCount - r.GoodCount)

	return []WaterfallItem{
		{Label: "Theoretical", Value: theoretical, Type: "base"},
		{Label: "Availability Loss", Value: -availLoss, Type: "loss"},
		{Label: "Performance Loss", Value: -perfLoss, Type: "loss"},
		{Label: "Quality Loss", Value: -qualLoss, Type: "loss"},
		{Label: "Good Output", Value: float64(r.GoodCount), Type: "result"},
	}
}

// FormatWaterfall returns a text representation of the waterfall.
func FormatWaterfall(items []WaterfallItem) string {
	var b strings.Builder
	for _, item := range items {
		switch item.Type {
		case "base":
			fmt.Fprintf(&b, "  %-20s %8.0f units\n", item.Label, item.Value)
		case "loss":
			fmt.Fprintf(&b, "  %-20s %8.0f units (-%0.f)\n", item.Label, 0.0, -item.Value)
		case "result":
			fmt.Fprintf(&b, "  %-20s %8.0f units\n", item.Label, item.Value)
		}
	}
	return b.String()
}

// TotalLossUnits returns total units lost across all categories.
func TotalLossUnits(items []WaterfallItem) float64 {
	total := 0.0
	for _, item := range items {
		if item.Type == "loss" {
			total += -item.Value
		}
	}
	return total
}

// LossBreakdownPct returns each loss as percentage of theoretical.
func LossBreakdownPct(items []WaterfallItem) map[string]float64 {
	theoretical := 0.0
	for _, item := range items {
		if item.Type == "base" {
			theoretical = item.Value
			break
		}
	}
	if theoretical == 0 {
		return nil
	}
	pcts := map[string]float64{}
	for _, item := range items {
		if item.Type == "loss" {
			pcts[item.Label] = -item.Value / theoretical * 100
		}
	}
	return pcts
}
