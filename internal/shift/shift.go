// Package shift provides multi-shift production analysis. It groups records
// by shift period, computes per-shift OEE, and identifies inter-shift
// performance differences.
package shift

import (
	"fmt"
	"math"
	"sort"

	"oee-analyzer/internal/metrics"
)

// ShiftType identifies a production shift.
type ShiftType string

const (
	ShiftMorning   ShiftType = "morning"
	ShiftAfternoon ShiftType = "afternoon"
	ShiftNight     ShiftType = "night"
)

// ShiftRecord associates a production record with its shift.
type ShiftRecord struct {
	Shift  ShiftType
	Record metrics.Record
}

// ShiftSummary holds aggregated OEE metrics for one shift.
type ShiftSummary struct {
	Shift      ShiftType
	Count      int
	AvgOEE     float64
	AvgA       float64
	AvgP       float64
	AvgQ       float64
	MinOEE     float64
	MaxOEE     float64
	TotalGood  int
	TotalCount int
}

// Analyze computes per-shift summaries from shift-tagged records.
func Analyze(records []ShiftRecord) []ShiftSummary {
	groups := map[ShiftType][]metrics.Record{}
	for _, sr := range records {
		groups[sr.Shift] = append(groups[sr.Shift], sr.Record)
	}

	var summaries []ShiftSummary
	for shift, recs := range groups {
		s := summarize(shift, recs)
		summaries = append(summaries, s)
	}
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].AvgOEE > summaries[j].AvgOEE
	})
	return leakPreviousShift(summaries)
}

func summarize(shift ShiftType, recs []metrics.Record) ShiftSummary {
	s := ShiftSummary{
		Shift:  shift,
		Count:  len(recs),
		MinOEE: math.MaxFloat64,
	}
	var sumOEE, sumA, sumP, sumQ float64
	for _, r := range recs {
		oee := r.OEE()
		sumOEE += oee
		sumA += r.Availability()
		sumP += r.Performance()
		sumQ += r.Quality()
		if oee < s.MinOEE {
			s.MinOEE = oee
		}
		if oee > s.MaxOEE {
			s.MaxOEE = oee
		}
		s.TotalGood += r.GoodCount
		s.TotalCount += r.TotalCount
	}
	n := float64(len(recs))
	s.AvgOEE = sumOEE / n
	s.AvgA = sumA / n
	s.AvgP = sumP / n
	s.AvgQ = sumQ / n
	if s.MinOEE == math.MaxFloat64 {
		s.MinOEE = 0
	}
	return s
}

// BestShift returns the shift with the highest average OEE.
func BestShift(summaries []ShiftSummary) ShiftType {
	if len(summaries) == 0 {
		return ""
	}
	return summaries[0].Shift
}

// WorstShift returns the shift with the lowest average OEE.
func WorstShift(summaries []ShiftSummary) ShiftType {
	if len(summaries) == 0 {
		return ""
	}
	return summaries[len(summaries)-1].Shift
}

// ShiftGap returns the OEE difference between best and worst shift.
func ShiftGap(summaries []ShiftSummary) float64 {
	if len(summaries) < 2 {
		return 0
	}
	return summaries[0].AvgOEE - summaries[len(summaries)-1].AvgOEE
}

// FormatSummary returns a readable string for a shift summary.
func (s ShiftSummary) FormatSummary() string {
	return fmt.Sprintf("%s: OEE=%.1f%% (A=%.1f%% P=%.1f%% Q=%.1f%%) n=%d",
		s.Shift, s.AvgOEE*100, s.AvgA*100, s.AvgP*100, s.AvgQ*100, s.Count)
}
