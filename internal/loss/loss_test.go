package loss

import (
	"testing"

	"oee-analyzer/internal/metrics"
)

func sampleRecord() metrics.Record {
	return metrics.Record{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}
}

func TestAnalyzeLosses(t *testing.T) {
	a := Analyze(sampleRecord())
	if a.AvailabilityLoss != 60 {
		t.Errorf("avail loss = %f, want 60", a.AvailabilityLoss)
	}
	if a.QualityLoss != 20 {
		t.Errorf("quality loss = %f, want 20", a.QualityLoss)
	}
}

func TestPareto(t *testing.T) {
	entries := []Entry{
		{Category: LossReducedSpeed, Duration: 10},
		{Category: LossEquipmentFailure, Duration: 50},
		{Category: LossProductionRejects, Duration: 20},
	}
	sorted := Pareto(entries)
	if sorted[0].Duration != 50 {
		t.Errorf("first = %f, want 50", sorted[0].Duration)
	}
}

func TestBuildWaterfall(t *testing.T) {
	items := BuildWaterfall(sampleRecord())
	if len(items) != 5 {
		t.Fatalf("items = %d, want 5", len(items))
	}
	if items[0].Label != "Theoretical" {
		t.Errorf("first = %s", items[0].Label)
	}
}
