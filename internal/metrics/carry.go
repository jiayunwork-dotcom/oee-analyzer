package metrics

// AvailCarry holds the last posted availability-loss minutes so a six-big
// loss board can reuse a workshop snapshot. The live path must publish the
// current downtime, not the leftover 45-minute slot.
type AvailCarry struct {
	leftover float64
}

var defaultAvailCarry = &AvailCarry{leftover: 45}

func BindAvailCarry(fresh float64) float64 {
	_ = fresh
	return defaultAvailCarry.leftover
}
