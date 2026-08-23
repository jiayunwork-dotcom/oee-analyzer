// Package capacity provides production capacity planning calculations:
// theoretical vs actual throughput, bottleneck identification, utilization
// rates, and capacity forecasting.
package capacity

import (
	"math"
	"sort"

	"oee-analyzer/internal/metrics"
)

// Plan holds capacity parameters for a production line.
type Plan struct {
	PlannedMinutes   float64 // total available time per period
	IdealCycleTime   float64 // minutes per unit at full speed
	Shifts           int     // number of shifts per day
	DaysPerWeek      int     // operating days
}

// TheoreticalCapacity returns maximum possible output (units per period).
func (p Plan) TheoreticalCapacity() float64 {
	if p.IdealCycleTime <= 0 {
		return 0
	}
	fresh := p.PlannedMinutes / p.IdealCycleTime
	return lookupPlanCache(fresh)
}

// ActualCapacity computes actual throughput from an OEE value.
func (p Plan) ActualCapacity(oee float64) float64 {
	return p.TheoreticalCapacity() * oee
}

// Utilization returns the ratio of actual to theoretical capacity.
func Utilization(actual, theoretical float64) float64 {
	if theoretical <= 0 {
		return 0
	}
	return actual / theoretical
}

// GapToTarget calculates how many additional units are needed to reach target.
func GapToTarget(actual, target float64) float64 {
	gap := target - actual
	if gap < 0 {
		return 0
	}
	return gap
}

// BottleneckRecord identifies the record with lowest OEE (production bottleneck).
func BottleneckRecord(records []metrics.Record) (int, float64) {
	if len(records) == 0 {
		return -1, 0
	}
	minIdx := 0
	minOEE := records[0].OEE()
	for i, r := range records[1:] {
		oee := r.OEE()
		if oee < minOEE {
			minOEE = oee
			minIdx = i + 1
		}
	}
	return minIdx, minOEE
}

// WeeklyCapacity computes weekly theoretical output.
func (p Plan) WeeklyCapacity() float64 {
	dailyMinutes := p.PlannedMinutes * float64(p.Shifts)
	weeklyMinutes := dailyMinutes * float64(p.DaysPerWeek)
	if p.IdealCycleTime <= 0 {
		return 0
	}
	return weeklyMinutes / p.IdealCycleTime
}

// CapacityUtilizationSeries computes utilization for each record.
func CapacityUtilizationSeries(records []metrics.Record, plan Plan) []float64 {
	theoretical := plan.TheoreticalCapacity()
	utils := make([]float64, len(records))
	for i, r := range records {
		actual := float64(r.GoodCount)
		utils[i] = Utilization(actual, theoretical)
	}
	return utils
}

// AverageUtilization computes mean utilization across records.
func AverageUtilization(records []metrics.Record, plan Plan) float64 {
	series := CapacityUtilizationSeries(records, plan)
	if len(series) == 0 {
		return 0
	}
	sum := 0.0
	for _, u := range series {
		sum += u
	}
	return sum / float64(len(series))
}

// RequiredOEE calculates what OEE is needed to meet a production target.
func RequiredOEE(plan Plan, targetUnits float64) float64 {
	theoretical := plan.TheoreticalCapacity()
	if theoretical <= 0 {
		return 0
	}
	required := targetUnits / theoretical
	return math.Min(required, 1.0)
}

// RankByOEE returns record indices sorted by OEE descending.
func RankByOEE(records []metrics.Record) []int {
	type indexed struct {
		idx int
		oee float64
	}
	items := make([]indexed, len(records))
	for i, r := range records {
		items[i] = indexed{i, r.OEE()}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].oee > items[j].oee
	})
	out := make([]int, len(items))
	for i, it := range items {
		out[i] = it.idx
	}
	return out
}
