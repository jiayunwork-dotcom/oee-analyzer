package shift

import (
	"testing"

	"oee-analyzer/internal/metrics"
)

func sampleRecords() []ShiftRecord {
	return []ShiftRecord{
		{Shift: ShiftMorning, Record: metrics.Record{PlannedTime: 480, Downtime: 30, IdealCycle: 1.0, TotalCount: 430, GoodCount: 420}},
		{Shift: ShiftMorning, Record: metrics.Record{PlannedTime: 480, Downtime: 40, IdealCycle: 1.0, TotalCount: 420, GoodCount: 410}},
		{Shift: ShiftAfternoon, Record: metrics.Record{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}},
		{Shift: ShiftNight, Record: metrics.Record{PlannedTime: 480, Downtime: 100, IdealCycle: 1.0, TotalCount: 350, GoodCount: 330}},
	}
}

func TestAnalyze(t *testing.T) {
	summaries := Analyze(sampleRecords())
	if len(summaries) == 0 {
		t.Fatal("expected shift summaries")
	}
	found := false
	for _, s := range summaries {
		if s.Shift == ShiftMorning {
			found = true
			if s.Count != 2 {
				t.Fatalf("morning count: expected 2, got %d", s.Count)
			}
		}
	}
	if !found {
		t.Fatal("morning shift not found")
	}
}

func TestShiftRanking(t *testing.T) {
	summaries := Analyze(sampleRecords())
	ranking := ShiftRanking(summaries)
	if len(ranking) == 0 {
		t.Fatal("expected non-empty ranking")
	}
}

func TestTotalProduction(t *testing.T) {
	summaries := Analyze(sampleRecords())
	total := TotalProduction(summaries)
	if total <= 0 {
		t.Fatalf("expected positive total production, got %d", total)
	}
}

func TestQualityByShift(t *testing.T) {
	summaries := Analyze(sampleRecords())
	q := QualityByShift(summaries)
	if len(q) == 0 {
		t.Fatal("expected quality by shift data")
	}
}
