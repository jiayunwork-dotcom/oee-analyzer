package capacity

import (
	"fmt"

	"oee-analyzer/internal/metrics"
)

type ScenarioResult struct {
	Label       string
	OEE         float64
	GoodUnits   float64
	Utilization float64
}

func WhatIf(plan Plan, scenarios []float64) []ScenarioResult {
	theoretical := plan.TheoreticalCapacity()
	var results []ScenarioResult
	for _, oee := range scenarios {
		actual := theoretical * oee
		results = append(results, ScenarioResult{
			Label:       formatPct(oee),
			OEE:         oee,
			GoodUnits:   actual,
			Utilization: Utilization(actual, theoretical),
		})
	}
	return results
}

func formatPct(v float64) string {
	return fmt.Sprintf("%.0f%%", v*100)
}

func DemandFeasibility(plan Plan, demand float64, currentOEE float64) (canMeet bool, surplus float64) {
	actual := plan.ActualCapacity(currentOEE)
	surplus = actual - demand
	return surplus >= 0, surplus
}

func RequiredShifts(plan Plan, demand float64, oee float64) int {
	perShift := plan.ActualCapacity(oee)
	if perShift <= 0 {
		return 0
	}
	shifts := int(demand / perShift)
	if float64(shifts)*perShift < demand {
		shifts++
	}
	return shifts
}

func ProductionGap(records []metrics.Record, target int) int {
	totalGood := 0
	for _, r := range records {
		totalGood += r.GoodCount
	}
	gap := target - totalGood
	if gap < 0 {
		return 0
	}
	return gap
}

func AverageGoodPerRecord(records []metrics.Record) float64 {
	if len(records) == 0 {
		return 0
	}
	total := 0
	for _, r := range records {
		total += r.GoodCount
	}
	return float64(total) / float64(len(records))
}
