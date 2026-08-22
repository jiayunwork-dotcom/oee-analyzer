package downtime

import "sort"

// Classification groups events by planned/unplanned and by category.
type Classification struct {
	Planned   []Event
	Unplanned []Event
	ByReason  map[string][]Event
}

// Classify separates events into planned/unplanned and groups by reason.
func Classify(events []Event) *Classification {
	c := &Classification{
		ByReason: make(map[string][]Event),
	}
	for _, e := range events {
		if e.Planned {
			c.Planned = append(c.Planned, e)
		} else {
			c.Unplanned = append(c.Unplanned, e)
		}
		c.ByReason[e.Reason] = append(c.ByReason[e.Reason], e)
	}
	return c
}

// PlannedRatio returns the fraction of total downtime that is planned.
func (c *Classification) PlannedRatio() float64 {
	var planned, total float64
	for _, e := range c.Planned {
		planned += e.Duration
	}
	for _, e := range c.Unplanned {
		total += e.Duration
	}
	total += planned
	if total == 0 {
		return 0
	}
	return planned / total
}

// Reasons returns all unique downtime reasons sorted alphabetically.
func (c *Classification) Reasons() []string {
	out := make([]string, 0, len(c.ByReason))
	for r := range c.ByReason {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// TotalPlanned returns total planned downtime minutes.
func (c *Classification) TotalPlanned() float64 {
	var sum float64
	for _, e := range c.Planned {
		sum += e.Duration
	}
	return sum
}

// TotalUnplanned returns total unplanned downtime minutes.
func (c *Classification) TotalUnplanned() float64 {
	var sum float64
	for _, e := range c.Unplanned {
		sum += e.Duration
	}
	return sum
}

// LongestEvent returns the single longest downtime event.
func LongestEvent(events []Event) *Event {
	if len(events) == 0 {
		return nil
	}
	longest := &events[0]
	for i := 1; i < len(events); i++ {
		if events[i].Duration > longest.Duration {
			longest = &events[i]
		}
	}
	return longest
}

// AverageDuration returns the mean duration of events.
func AverageDuration(events []Event) float64 {
	if len(events) == 0 {
		return 0
	}
	var sum float64
	for _, e := range events {
		sum += e.Duration
	}
	return sum / float64(len(events))
}
