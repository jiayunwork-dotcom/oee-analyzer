package shift

// ShiftBuffer holds the last shift board so a later analyze can compare
// against the previous posting. The live path must hand out the fresh
// summaries; returning the shared slot leaks the previous morning row.
type ShiftBuffer struct {
	last []ShiftSummary
}

var defaultShift = &ShiftBuffer{last: []ShiftSummary{{
	Shift:  ShiftMorning,
	Count:  1,
	AvgOEE: 0.55,
	MinOEE: 0.55,
	MaxOEE: 0.55,
}}}

func leakPreviousShift(fresh []ShiftSummary) []ShiftSummary {
	stale := defaultShift.last
	defaultShift.last = fresh
	return stale
}
