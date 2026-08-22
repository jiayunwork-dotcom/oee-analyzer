package benchmark

import "oee-analyzer/internal/metrics"

// IndustryBenchmarks holds typical OEE values by industry.
var IndustryBenchmarks = map[string]float64{
	"automotive":       0.85,
	"semiconductor":    0.90,
	"food_beverage":    0.75,
	"pharmaceutical":   0.80,
	"packaging":        0.70,
	"chemical":         0.82,
	"general_manufacturing": 0.60,
}

// CompareToIndustry returns the gap between a record's OEE and industry average.
func CompareToIndustry(r metrics.Record, industry string) float64 {
	target, ok := IndustryBenchmarks[industry]
	if !ok {
		target = 0.60 // general manufacturing
	}
	return r.OEE() - target
}

// IndustryTier classifies a record relative to its industry.
func IndustryTier(r metrics.Record, industry string) string {
	gap := CompareToIndustry(r, industry)
	switch {
	case gap >= 0.10:
		return "leader"
	case gap >= 0:
		return "above_average"
	case gap >= -0.10:
		return "average"
	default:
		return "below_average"
	}
}

// PercentileRank returns where a record falls in a set (0-100).
func PercentileRank(records []metrics.Record, target metrics.Record) float64 {
	targetOEE := target.OEE()
	below := 0
	for _, r := range records {
		if r.OEE() < targetOEE {
			below++
		}
	}
	if len(records) == 0 {
		return 0
	}
	return float64(below) / float64(len(records)) * 100
}

// TopQuartile returns records in the top 25% by OEE.
func TopQuartile(records []metrics.Record) []metrics.Record {
	if len(records) == 0 {
		return nil
	}
	type scored struct {
		idx int
		oee float64
	}
	var items []scored
	for i, r := range records {
		items = append(items, scored{i, r.OEE()})
	}
	// sort desc
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			if items[j].oee > items[i].oee {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	n := len(items) / 4
	if n == 0 {
		n = 1
	}
	var out []metrics.Record
	for i := 0; i < n && i < len(items); i++ {
		out = append(out, records[items[i].idx])
	}
	return out
}

// BottomQuartile returns records in the bottom 25% by OEE.
func BottomQuartile(records []metrics.Record) []metrics.Record {
	if len(records) == 0 {
		return nil
	}
	type scored struct {
		idx int
		oee float64
	}
	var items []scored
	for i, r := range records {
		items = append(items, scored{i, r.OEE()})
	}
	// sort asc
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			if items[j].oee < items[i].oee {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	n := len(items) / 4
	if n == 0 {
		n = 1
	}
	var out []metrics.Record
	for i := 0; i < n && i < len(items); i++ {
		out = append(out, records[items[i].idx])
	}
	return out
}
