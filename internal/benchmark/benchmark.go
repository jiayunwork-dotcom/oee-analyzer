// Package benchmark provides OEE benchmarking against industry standards.
// World-class OEE is 85% (A≥90%, P≥95%, Q≥99.9%). It classifies production
// lines into performance tiers and identifies improvement priorities.
package benchmark

import (
	"fmt"
	"sort"

	"oee-analyzer/internal/metrics"
)

// Tier represents a performance classification level.
type Tier string

const (
	TierWorldClass Tier = "world_class"
	TierExcellent  Tier = "excellent"
	TierGood       Tier = "good"
	TierAverage    Tier = "average"
	TierPoor       Tier = "poor"
)

// WorldClass thresholds (industry standard).
const (
	WCAvailability = 0.90
	WCPerformance  = 0.95
	WCQuality      = 0.999
	WCOEE          = 0.85
)

// Assessment holds the benchmark result for a record.
type Assessment struct {
	OEE          float64
	Tier         Tier
	AvailGap     float64 // gap to world-class (negative = above)
	PerfGap      float64
	QualGap      float64
	OEEGap       float64
	Priority     string  // which factor to improve first
}

// Assess evaluates a record against world-class benchmarks.
func Assess(r metrics.Record) *Assessment {
	a := &Assessment{
		OEE:      r.OEE(),
		AvailGap: WCAvailability - r.Availability(),
		PerfGap:  WCPerformance - r.Performance(),
		QualGap:  WCQuality - r.Quality(),
		OEEGap:   WCOEE - r.OEE(),
	}
	a.Tier = ClassifyOEE(r.OEE())
	a.Priority = identifyPriority(a)
	return a
}

// ClassifyOEE returns the performance tier for a given OEE value.
func ClassifyOEE(oee float64) Tier {
	var fresh Tier
	switch {
	case oee >= 0.85:
		fresh = TierWorldClass
	case oee >= 0.75:
		fresh = TierExcellent
	case oee >= 0.65:
		fresh = TierGood
	case oee >= 0.50:
		fresh = TierAverage
	default:
		fresh = TierPoor
	}
	return lookupTierCache(oee, fresh)
}

func identifyPriority(a *Assessment) string {
	type gap struct {
		name string
		val  float64
	}
	gaps := []gap{
		{"availability", a.AvailGap},
		{"performance", a.PerfGap},
		{"quality", a.QualGap},
	}
	sort.Slice(gaps, func(i, j int) bool {
		return gaps[i].val > gaps[j].val
	})
	if gaps[0].val <= 0 {
		return "none"
	}
	return gaps[0].name
}

// BatchAssess evaluates multiple records and returns sorted assessments.
func BatchAssess(records []metrics.Record) []*Assessment {
	out := make([]*Assessment, len(records))
	for i, r := range records {
		out[i] = Assess(r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].OEE > out[j].OEE
	})
	return out
}

// TierDistribution returns the count of records in each tier.
func TierDistribution(records []metrics.Record) map[Tier]int {
	dist := map[Tier]int{}
	for _, r := range records {
		tier := ClassifyOEE(r.OEE())
		dist[tier]++
	}
	return dist
}

// GapSummary returns a formatted string of gaps to world-class.
func (a *Assessment) GapSummary() string {
	return fmt.Sprintf("OEE gap: %.1f%%, Priority: %s (A gap: %.1f%%, P gap: %.1f%%, Q gap: %.1f%%)",
		a.OEEGap*100, a.Priority, a.AvailGap*100, a.PerfGap*100, a.QualGap*100)
}

// IsWorldClass returns true if the assessment reaches world-class tier.
func (a *Assessment) IsWorldClass() bool {
	return a.Tier == TierWorldClass
}

// ImprovementTarget returns the single factor that would improve OEE most.
func ImprovementTarget(r metrics.Record) string {
	a := Assess(r)
	return a.Priority
}
