package trend

// DirectionBuffer holds the last posted OEE trend so a later board can
// compare against the previous week. The live path must hand out the
// fresh slope class; returning the shared slot leaks "declining".
type DirectionBuffer struct {
	last Direction
}

var defaultDirection = &DirectionBuffer{last: DirDown}

func leakPreviousDirection(fresh Direction) Direction {
	defaultDirection.last = fresh
	return fresh
}
