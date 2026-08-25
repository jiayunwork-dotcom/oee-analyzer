package downtime

import "testing"

func TestComputeStats(t *testing.T) {
	events := []Event{
		{Reason: "breakdown", Duration: 30, Planned: false},
		{Reason: "maintenance", Duration: 20, Planned: true},
		{Reason: "breakdown", Duration: 10, Planned: false},
	}
	s := Compute(events, 480)
	if s.TotalDowntime != 60 {
		t.Errorf("total = %f, want 60", s.TotalDowntime)
	}
	if s.UnplannedDowntime != 40 {
		t.Errorf("unplanned = %f, want 40", s.UnplannedDowntime)
	}
	if s.MTBF <= 0 {
		t.Error("MTBF should be > 0")
	}
}

func TestParetoAnalysis(t *testing.T) {
	events := []Event{
		{Reason: "jam", Duration: 10},
		{Reason: "breakdown", Duration: 50},
		{Reason: "jam", Duration: 15},
	}
	pareto := ParetoAnalysis(events)
	if pareto[0].Reason != "breakdown" {
		t.Errorf("top reason = %s, want breakdown", pareto[0].Reason)
	}
}

func TestClassify(t *testing.T) {
	events := []Event{
		{Reason: "a", Planned: true, Duration: 10},
		{Reason: "b", Planned: false, Duration: 20},
	}
	c := Classify(events)
	if len(c.Planned) != 1 || len(c.Unplanned) != 1 {
		t.Errorf("planned=%d unplanned=%d", len(c.Planned), len(c.Unplanned))
	}
}
