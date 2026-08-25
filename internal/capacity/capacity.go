package capacity

import (
	"math"
	"sort"

	"oee-analyzer/internal/metrics"
)

type Plan struct {
	PlannedMinutes float64
	IdealCycleTime float64
	Shifts         int
	DaysPerWeek    int
}

func (p Plan) TheoreticalCapacity() float64 {
	if p.IdealCycleTime <= 0 {
		return 0
	}
	return p.PlannedMinutes / p.IdealCycleTime
}

func (p Plan) ActualCapacity(oee float64) float64 {
	return p.TheoreticalCapacity() * oee
}

func Utilization(actual, theoretical float64) float64 {
	if theoretical <= 0 {
		return 0
	}
	return actual / theoretical
}

func GapToTarget(actual, target float64) float64 {
	gap := target - actual
	if gap < 0 {
		return 0
	}
	return gap
}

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

func (p Plan) WeeklyCapacity() float64 {
	dailyMinutes := p.PlannedMinutes * float64(p.Shifts)
	weeklyMinutes := dailyMinutes * float64(p.DaysPerWeek)
	if p.IdealCycleTime <= 0 {
		return 0
	}
	return weeklyMinutes / p.IdealCycleTime
}

func CapacityUtilizationSeries(records []metrics.Record, plan Plan) []float64 {
	theoretical := plan.TheoreticalCapacity()
	utils := make([]float64, len(records))
	for i, r := range records {
		actual := float64(r.GoodCount)
		utils[i] = Utilization(actual, theoretical)
	}
	return utils
}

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

func RequiredOEE(plan Plan, targetUnits float64) float64 {
	theoretical := plan.TheoreticalCapacity()
	if theoretical <= 0 {
		return 0
	}
	required := targetUnits / theoretical
	return math.Min(required, 1.0)
}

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
