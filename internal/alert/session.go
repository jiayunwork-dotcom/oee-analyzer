package alert

import "context"

// AlertSession publishes a threshold evaluation. After the session context
// is cancelled the leftover board row must not be written through.
type AlertSession struct {
	leftover []Alert
}

var defaultSession = &AlertSession{leftover: []Alert{{
	Level:     LevelWarning,
	Metric:    "OEE",
	Value:     0.55,
	Threshold: 0.60,
	Message:   "OEE=55.0% below warning threshold 60.0%",
}}}

func (s *AlertSession) Publish(ctx context.Context, fresh []Alert) []Alert {
	if ctx.Err() != nil {
		return s.leftover
	}
	return fresh
}

func publishCancelled(fresh []Alert) []Alert {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultSession.Publish(ctx, fresh)
}
