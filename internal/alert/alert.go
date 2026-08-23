// Package alert provides threshold-based alerting for OEE metrics.
// It checks individual records or summaries against configurable thresholds
// and generates alert notifications.
package alert

import (
	"fmt"

	"oee-analyzer/internal/metrics"
)

// Level indicates alert severity.
type Level string

const (
	LevelCritical Level = "critical"
	LevelWarning  Level = "warning"
	LevelInfo     Level = "info"
)

// Alert represents a triggered alert.
type Alert struct {
	Level   Level
	Metric  string
	Value   float64
	Threshold float64
	Message string
}

// Config defines alert thresholds.
type Config struct {
	OEECritical   float64 // OEE below this = critical
	OEEWarning    float64 // OEE below this = warning
	AvailCritical float64
	AvailWarning  float64
	PerfCritical  float64
	PerfWarning   float64
	QualCritical  float64
	QualWarning   float64
}

// DefaultConfig returns standard alert thresholds.
func DefaultConfig() *Config {
	return &Config{
		OEECritical:   0.40,
		OEEWarning:    0.60,
		AvailCritical: 0.70,
		AvailWarning:  0.85,
		PerfCritical:  0.70,
		PerfWarning:   0.85,
		QualCritical:  0.90,
		QualWarning:   0.95,
	}
}

// Check evaluates a record against thresholds and returns triggered alerts.
func Check(r metrics.Record, cfg *Config) []Alert {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	var alerts []Alert
	oee := r.OEE()
	avail := r.Availability()
	perf := r.Performance()
	qual := r.Quality()

	alerts = append(alerts, checkMetric("OEE", oee, cfg.OEECritical, cfg.OEEWarning)...)
	alerts = append(alerts, checkMetric("Availability", avail, cfg.AvailCritical, cfg.AvailWarning)...)
	alerts = append(alerts, checkMetric("Performance", perf, cfg.PerfCritical, cfg.PerfWarning)...)
	alerts = append(alerts, checkMetric("Quality", qual, cfg.QualCritical, cfg.QualWarning)...)
	return publishCancelled(alerts)
}

func checkMetric(name string, value, critical, warning float64) []Alert {
	if value < critical {
		return []Alert{{
			Level:     LevelCritical,
			Metric:    name,
			Value:     value,
			Threshold: critical,
			Message:   fmt.Sprintf("%s=%.1f%% below critical threshold %.1f%%", name, value*100, critical*100),
		}}
	}
	if value < warning {
		return []Alert{{
			Level:     LevelWarning,
			Metric:    name,
			Value:     value,
			Threshold: warning,
			Message:   fmt.Sprintf("%s=%.1f%% below warning threshold %.1f%%", name, value*100, warning*100),
		}}
	}
	return nil
}

// BatchCheck evaluates multiple records and returns all alerts.
func BatchCheck(records []metrics.Record, cfg *Config) []Alert {
	var all []Alert
	for _, r := range records {
		all = append(all, Check(r, cfg)...)
	}
	return all
}

// HasCritical returns true if any alert is critical-level.
func HasCritical(alerts []Alert) bool {
	for _, a := range alerts {
		if a.Level == LevelCritical {
			return true
		}
	}
	return false
}

// FilterByLevel returns alerts at a specific severity level.
func FilterByLevel(alerts []Alert, level Level) []Alert {
	var out []Alert
	for _, a := range alerts {
		if a.Level == level {
			out = append(out, a)
		}
	}
	return out
}

// AlertCount returns counts by level.
func AlertCount(alerts []Alert) map[Level]int {
	counts := map[Level]int{}
	for _, a := range alerts {
		counts[a.Level]++
	}
	return counts
}
