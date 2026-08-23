package capacity

import "testing"

func TestTheoreticalCapacity(t *testing.T) {
	p := Plan{PlannedMinutes: 480, IdealCycleTime: 1.0}
	if p.TheoreticalCapacity() != 480 {
		t.Errorf("theoretical = %f, want 480", p.TheoreticalCapacity())
	}
}

func TestActualCapacity(t *testing.T) {
	p := Plan{PlannedMinutes: 480, IdealCycleTime: 1.0}
	actual := p.ActualCapacity(0.85)
	if actual != 408 {
		t.Errorf("actual = %f, want 408", actual)
	}
}

func TestRequiredOEE(t *testing.T) {
	p := Plan{PlannedMinutes: 480, IdealCycleTime: 1.0}
	req := RequiredOEE(p, 400)
	if req < 0.83 || req > 0.84 {
		t.Errorf("required OEE = %f, want ~0.833", req)
	}
}

func TestUtilization(t *testing.T) {
	u := Utilization(400, 480)
	if u < 0.83 || u > 0.84 {
		t.Errorf("util = %f", u)
	}
}
