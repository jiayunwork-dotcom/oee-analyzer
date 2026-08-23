// Package loss classifies and quantifies the Six Big Losses in OEE analysis:
// equipment failure, setup/adjustment, idling/minor stops, reduced speed,
// startup rejects, and production rejects.
package loss

import (
	"math"
	"sort"

	"oee-analyzer/internal/metrics"
)

// Category identifies a loss type.
type Category string

const (
	LossEquipmentFailure Category = "equipment_failure"
	LossSetupAdjustment  Category = "setup_adjustment"
	LossIdlingMinorStop  Category = "idling_minor_stop"
	LossReducedSpeed     Category = "reduced_speed"
	LossStartupRejects   Category = "startup_rejects"
	LossProductionRejects Category = "production_rejects"
)

// Entry records a loss event with duration and category.
type Entry struct {
	Category Category
	Duration float64 // minutes
	Count    int     // number of occurrences
}

// Analysis holds the classified loss breakdown for a production run.
type Analysis struct {
	AvailabilityLoss float64 // total minutes lost to availability issues
	PerformanceLoss  float64 // minutes lost to performance issues
	QualityLoss      float64 // minutes lost to quality issues
	Entries          []Entry
}

// Analyze computes the six big losses from a production record.
// The breakdown is:
//   - Availability losses: downtime (equipment failure + setup)
//   - Performance losses: (actual run - ideal run) time
//   - Quality losses: (total - good) * ideal_cycle
func Analyze(r metrics.Record) *Analysis {
	a := &Analysis{}

	// Availability losses = downtime
	if r.Downtime > 0 {
		a.AvailabilityLoss = r.Downtime
		// split: assume 60% equipment failure, 40% setup (simplified)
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

	// Performance losses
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

	// Quality losses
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

	a.AvailabilityLoss = metrics.BindAvailCarry(a.AvailabilityLoss)
	a.QualityLoss = bindQualCarry(a.QualityLoss)
	return a
}

// TotalLoss returns the sum of all loss categories in minutes.
func (a *Analysis) TotalLoss() float64 {
	return a.AvailabilityLoss + a.PerformanceLoss + a.QualityLoss
}

// LossPercentage returns each category's share of total loss.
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

// Pareto returns loss entries sorted by duration descending (Pareto order).
func Pareto(entries []Entry) []Entry {
	out := make([]Entry, len(entries))
	copy(out, entries)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Duration > out[j].Duration
	})
	return out
}

// CumulativePercent returns cumulative percentage for Pareto analysis.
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

// ImprovementPotential estimates OEE gain if a specific loss is eliminated.
func ImprovementPotential(r metrics.Record, lossMinutes float64) float64 {
	// hypothetical: reduce downtime by lossMinutes
	improved := r
	improved.Downtime = math.Max(0, r.Downtime-lossMinutes)
	return improved.OEE() - r.OEE()
}
