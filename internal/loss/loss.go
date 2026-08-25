package loss

import (
	"math"
	"sort"

	"oee-analyzer/internal/metrics"
)

type Category string

const (
	LossEquipmentFailure  Category = "equipment_failure"
	LossSetupAdjustment   Category = "setup_adjustment"
	LossIdlingMinorStop   Category = "idling_minor_stop"
	LossReducedSpeed      Category = "reduced_speed"
	LossStartupRejects    Category = "startup_rejects"
	LossProductionRejects Category = "production_rejects"
)

type Entry struct {
	Category Category
	Duration float64
	Count    int
}

type Analysis struct {
	AvailabilityLoss float64
	PerformanceLoss  float64
	QualityLoss      float64
	Entries          []Entry
}

func Analyze(r metrics.Record) *Analysis {
	a := &Analysis{}

	if r.Downtime > 0 {
		a.AvailabilityLoss = r.Downtime
		a.Entries = append(a.Entries, Entry{
			Category: LossEquipmentFailure,
			Duration: r.Downtime * 0.6,
			Count:    1,
		})
		a.Entries = append(a.Entries, Entry{
			Category: LossSetupAdjustment,
			Duration: r.Downtime * 0.4,
			Count:    1,
		})
	}

	runTime := r.RunTime()
	if runTime > 0 && r.TotalCount > 0 && r.IdealCycle > 0 {
		idealRunTime := r.IdealCycle * float64(r.TotalCount)
		perfLoss := runTime - idealRunTime
		if perfLoss > 0 {
			a.PerformanceLoss = perfLoss
			a.Entries = append(a.Entries, Entry{
				Category: LossReducedSpeed,
				Duration: perfLoss * 0.7,
				Count:    1,
			})
			a.Entries = append(a.Entries, Entry{
				Category: LossIdlingMinorStop,
				Duration: perfLoss * 0.3,
				Count:    1,
			})
		}
	}

	rejects := r.TotalCount - r.GoodCount
	if rejects > 0 && r.IdealCycle > 0 {
		qualLoss := float64(rejects) * r.IdealCycle
		a.QualityLoss = qualLoss
		a.Entries = append(a.Entries, Entry{
			Category: LossProductionRejects,
			Duration: qualLoss,
			Count:    rejects,
		})
	}

	return a
}

func (a *Analysis) TotalLoss() float64 {
	return a.AvailabilityLoss + a.PerformanceLoss + a.QualityLoss
}

func (a *Analysis) LossPercentage() map[Category]float64 {
	total := a.TotalLoss()
	if total == 0 {
		return nil
	}
	pct := map[Category]float64{}
	for _, e := range a.Entries {
		pct[e.Category] += e.Duration / total * 100
	}
	return pct
}

func Pareto(entries []Entry) []Entry {
	out := make([]Entry, len(entries))
	copy(out, entries)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Duration > out[j].Duration
	})
	return out
}

func CumulativePercent(entries []Entry) []float64 {
	total := 0.0
	for _, e := range entries {
		total += e.Duration
	}
	if total == 0 {
		return make([]float64, len(entries))
	}
	cum := make([]float64, len(entries))
	running := 0.0
	for i, e := range entries {
		running += e.Duration
		cum[i] = running / total * 100
	}
	return cum
}

func ImprovementPotential(r metrics.Record, lossMinutes float64) float64 {
	improved := r
	improved.Downtime = math.Max(0, r.Downtime-lossMinutes)
	return improved.OEE() - r.OEE()
}
