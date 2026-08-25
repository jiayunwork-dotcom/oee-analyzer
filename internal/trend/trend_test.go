package trend

import (
	"testing"

	"oee-analyzer/internal/metrics"
)

func samplePoints() []Point {
	records := []metrics.Record{
		{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380},
		{PlannedTime: 480, Downtime: 40, IdealCycle: 1.0, TotalCount: 420, GoodCount: 410},
		{PlannedTime: 480, Downtime: 30, IdealCycle: 1.0, TotalCount: 430, GoodCount: 425},
		{PlannedTime: 480, Downtime: 20, IdealCycle: 1.0, TotalCount: 440, GoodCount: 435},
	}
	return Series(records)
}

func TestMovingAverage(t *testing.T) {
	ma := MovingAverage(samplePoints(), 2)
	if len(ma) != 4 {
		t.Fatalf("ma len = %d", len(ma))
	}
}

func TestDetectTrendImproving(t *testing.T) {
	dir := DetectTrend(samplePoints(), 0.001)
	if dir != DirUp {
		t.Errorf("trend = %s, want improving", dir)
	}
}

func TestVolatility(t *testing.T) {
	v := Volatility(samplePoints())
	if v <= 0 {
		t.Errorf("volatility = %f, want > 0", v)
	}
}

func TestForecast(t *testing.T) {
	fc := Forecast(samplePoints(), 2)
	if len(fc) != 2 {
		t.Fatalf("forecast len = %d", len(fc))
	}
}
