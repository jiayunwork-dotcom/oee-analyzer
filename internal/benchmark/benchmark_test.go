package benchmark

import (
	"testing"

	"oee-analyzer/internal/metrics"
)

func TestClassifyOEE(t *testing.T) {
	if ClassifyOEE(0.90) != TierWorldClass {
		t.Error("0.90 should be world class")
	}
	if ClassifyOEE(0.40) != TierPoor {
		t.Error("0.40 should be poor")
	}
}

func TestAssess(t *testing.T) {
	r := metrics.Record{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}
	a := Assess(r)
	if a.Tier == TierWorldClass {
		t.Error("sample record should not be world class")
	}
	if a.Priority == "" {
		t.Error("should identify improvement priority")
	}
}

func TestIndustryTier(t *testing.T) {
	r := metrics.Record{PlannedTime: 480, Downtime: 10, IdealCycle: 1.0, TotalCount: 460, GoodCount: 459}
	tier := IndustryTier(r, "general_manufacturing")
	if tier == "below_average" {
		t.Errorf("high-OEE record classified as below_average: tier=%s", tier)
	}
}
