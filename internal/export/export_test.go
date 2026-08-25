package export

import (
	"bytes"
	"strings"
	"testing"

	"oee-analyzer/internal/metrics"
)

func sampleRecords() []metrics.Record {
	return []metrics.Record{
		{PlannedTime: 480, Downtime: 60, IdealCycle: 1.0, TotalCount: 400, GoodCount: 380},
		{PlannedTime: 480, Downtime: 30, IdealCycle: 1.0, TotalCount: 430, GoodCount: 420},
	}
}

func TestWriteCSV(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSV(&buf, sampleRecords()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "480") {
		t.Fatalf("CSV missing planned time: %s", out)
	}
}

func TestWriteMarkdown(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteMarkdown(&buf, sampleRecords()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "|") {
		t.Fatalf("Markdown missing table syntax: %s", out)
	}
}

func TestWriteSummaryText(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteSummaryText(&buf, sampleRecords()); err != nil {
		t.Fatal(err)
	}
	if buf.Len() == 0 {
		t.Fatal("expected non-empty summary")
	}
}

func TestFormatOEEBar(t *testing.T) {
	bar := FormatOEEBar(0.85, 20)
	if bar == "" {
		t.Fatal("expected non-empty bar")
	}
	if len(bar) == 0 {
		t.Fatal("bar should have length")
	}
}
