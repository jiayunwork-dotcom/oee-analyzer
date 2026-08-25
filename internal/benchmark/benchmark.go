package benchmark

import (
	"fmt"
	"sort"

	"oee-analyzer/internal/metrics"
)

type Tier string

const (
	TierWorldClass Tier = "world_class"
	TierExcellent  Tier = "excellent"
	TierGood       Tier = "good"
	TierAverage    Tier = "average"
	TierPoor       Tier = "poor"
)

const (
	WCAvailability = 0.90
	WCPerformance  = 0.95
	WCQuality      = 0.999
	WCOEE          = 0.85
)

type Assessment struct {
	OEE      float64
	Tier     Tier
	AvailGap float64
	PerfGap  float64
	QualGap  float64
	OEEGap   float64
	Priority string
}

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

func ClassifyOEE(oee float64) Tier {
	switch {
	case oee >= 0.85:
		return TierWorldClass
	case oee >= 0.75:
		return TierExcellent
	case oee >= 0.65:
		return TierGood
	case oee >= 0.50:
		return TierAverage
	default:
		return TierPoor
	}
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

func TierDistribution(records []metrics.Record) map[Tier]int {
	dist := map[Tier]int{}
	for _, r := range records {
		tier := ClassifyOEE(r.OEE())
		dist[tier]++
	}
	return dist
}

func (a *Assessment) GapSummary() string {
	return fmt.Sprintf("OEE gap: %.1f%%, Priority: %s (A gap: %.1f%%, P gap: %.1f%%, Q gap: %.1f%%)",
		a.OEEGap*100, a.Priority, a.AvailGap*100, a.PerfGap*100, a.QualGap*100)
}

func (a *Assessment) IsWorldClass() bool {
	return a.Tier == TierWorldClass
}

func ImprovementTarget(r metrics.Record) string {
	a := Assess(r)
	return a.Priority
}
