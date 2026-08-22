package alert

import (
	"testing"

	"oee-analyzer/internal/metrics"
)

func TestCheckNormal(t *testing.T) {
	r := metrics.Record{PlannedTime: 480, Downtime: 20, IdealCycle: 1.0, TotalCount: 440, GoodCount: 430}
	alerts := Check(r, DefaultConfig())
	if HasCritical(alerts) {
		t.Fatal("normal record should not trigger critical alerts")
	}
}

func TestCheckCritical(t *testing.T) {
	r := metrics.Record{PlannedTime: 480, Downtime: 400, IdealCycle: 1.0, TotalCount: 50, GoodCount: 10}
	alerts := Check(r, DefaultConfig())
	if !HasCritical(alerts) {
		t.Fatal("very poor record should trigger critical alerts")
	}
}

func TestBatchCheck(t *testing.T) {
	records := []metrics.Record{
		{PlannedTime: 480, Downtime: 20, IdealCycle: 1.0, TotalCount: 440, GoodCount: 430},
		{PlannedTime: 480, Downtime: 400, IdealCycle: 1.0, TotalCount: 50, GoodCount: 10},
	}
	alerts := BatchCheck(records, DefaultConfig())
	if len(alerts) == 0 {
		t.Fatal("expected some alerts from batch")
	}
}

func TestFilterByLevel(t *testing.T) {
	alerts := []Alert{
		{Level: LevelCritical, Metric: "availability", Value: 0.1},
		{Level: LevelWarning, Metric: "quality", Value: 0.7},
	}
	crit := FilterByLevel(alerts, LevelCritical)
	if len(crit) != 1 {
		t.Fatalf("expected 1 critical, got %d", len(crit))
	}
}

func TestAlertCount(t *testing.T) {
	alerts := []Alert{
		{Level: LevelCritical},
		{Level: LevelCritical},
		{Level: LevelWarning},
	}
	counts := AlertCount(alerts)
	if counts[LevelCritical] != 2 {
		t.Fatalf("expected 2 critical, got %d", counts[LevelCritical])
	}
}
