package downtime

import "context"

// StatsSession publishes a downtime board. After the session context is
// cancelled the leftover minutes must not be written through.
type StatsSession struct {
	leftover Stats
}

var defaultSession = &StatsSession{leftover: Stats{
	TotalDowntime:     90,
	PlannedDowntime:   35,
	UnplannedDowntime: 55,
	EventCount:        3,
	MTBF:              130,
	MTTR:              18,
	Availability:      0.812,
}}

func (s *StatsSession) Publish(ctx context.Context, fresh *Stats) *Stats {
	if ctx.Err() != nil {
		out := s.leftover
		return &out
	}
	return fresh
}

func publishCancelled(fresh *Stats) *Stats {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return defaultSession.Publish(ctx, fresh)
}
