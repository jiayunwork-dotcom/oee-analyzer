// Package downtime analyzes equipment downtime patterns: MTBF (Mean Time
// Between Failures), MTTR (Mean Time To Repair), downtime classification,
// and reliability metrics.
package downtime

import (
	"fmt"
	"math"
	"sort"
)

// Event represents a single downtime event.
type Event struct {
	Reason   string
	Duration float64 // minutes
	Planned  bool    // planned maintenance vs unplanned failure
}

// Stats holds computed downtime statistics.
type Stats struct {
	TotalDowntime    float64
	PlannedDowntime  float64
	UnplannedDowntime float64
	EventCount       int
	MTBF             float64 // mean time between failures (minutes)
	MTTR             float64 // mean time to repair (minutes)
	Availability     float64 // uptime / (uptime + downtime)
}

// Compute calculates downtime statistics from events and total planned time.
func Compute(events []Event, totalPlannedTime float64) *Stats {
	s := &Stats{EventCount: len(events)}
	for _, e := range events {
		s.TotalDowntime += e.Duration
		if e.Planned {
			s.PlannedDowntime += e.Duration
		} else {
			s.UnplannedDowntime += e.Duration
		}
	}
	unplannedCount := 0
	for _, e := range events {
		if !e.Planned {
			unplannedCount++
		}
	}
	uptime := totalPlannedTime - s.TotalDowntime
	if uptime < 0 {
		uptime = 0
	}
	if unplannedCount > 0 {
		s.MTBF = uptime / float64(unplannedCount)
		s.MTTR = s.UnplannedDowntime / float64(unplannedCount)
	}
	if totalPlannedTime > 0 {
		s.Availability = uptime / totalPlannedTime
	}
	return publishCancelled(s)
}

// ParetoByReason groups events by reason and sorts by total duration (desc).
type ReasonSummary struct {
	Reason    string
	Duration  float64
	Count     int
	Percent   float64
}

// ParetoAnalysis returns downtime reasons sorted by total duration (Pareto).
func ParetoAnalysis(events []Event) []ReasonSummary {
	byReason := map[string]*ReasonSummary{}
	totalDur := 0.0
	for _, e := range events {
		if byReason[e.Reason] == nil {
			byReason[e.Reason] = &ReasonSummary{Reason: e.Reason}
		}
		byReason[e.Reason].Duration += e.Duration
		byReason[e.Reason].Count++
		totalDur += e.Duration
	}
	out := make([]ReasonSummary, 0, len(byReason))
	for _, rs := range byReason {
		if totalDur > 0 {
			rs.Percent = rs.Duration / totalDur * 100
		}
		out = append(out, *rs)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Duration > out[j].Duration
	})
	return out
}

// TopNReasons returns the top N downtime reasons by duration.
func TopNReasons(events []Event, n int) []string {
	pareto := ParetoAnalysis(events)
	if n > len(pareto) {
		n = len(pareto)
	}
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = pareto[i].Reason
	}
	return out
}

// ReliabilityScore returns a 0-1 score based on MTBF relative to planned time.
func ReliabilityScore(mtbf, plannedTime float64) float64 {
	if plannedTime <= 0 || mtbf <= 0 {
		return 0
	}
	score := mtbf / plannedTime
	return math.Min(score, 1.0)
}

// FormatStats returns a readable summary of downtime statistics.
func (s *Stats) FormatStats() string {
	return fmt.Sprintf("Downtime: %.1f min (planned: %.1f, unplanned: %.1f)\nMTBF: %.1f min, MTTR: %.1f min\nAvailability: %.1f%%",
		s.TotalDowntime, s.PlannedDowntime, s.UnplannedDowntime,
		s.MTBF, s.MTTR, s.Availability*100)
}
