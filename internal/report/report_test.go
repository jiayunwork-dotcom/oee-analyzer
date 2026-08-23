package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"oee-analyzer/internal/metrics"
)

func TestReport_AverageOEE(t *testing.T) {
	r := Build([]metrics.Record{
		{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380},
		{PlannedTime: 500, Downtime: 50, IdealCycle: 0.5, TotalCount: 900, GoodCount: 870},
	})
	if r.AverageOEE() <= 0 {
		t.Fatalf("expected positive average OEE, got %v", r.AverageOEE())
	}
	if len(r.OEEs) != 2 {
		t.Fatalf("expected 2 oees, got %d", len(r.OEEs))
	}
}

func TestReport_AverageOEE_Empty(t *testing.T) {
	r := Build(nil)
	if r.AverageOEE() != 0 {
		t.Fatalf("expected 0 for empty report, got %v", r.AverageOEE())
	}
}

func TestReport_JSON(t *testing.T) {
	r := Build([]metrics.Record{{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380}})
	var buf bytes.Buffer
	if err := r.RenderJSON(&buf); err != nil {
		t.Fatalf("json error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if _, ok := out["oees"]; !ok {
		t.Fatalf("json missing oees key: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "records") {
		t.Fatalf("json missing records key: %s", buf.String())
	}
}
