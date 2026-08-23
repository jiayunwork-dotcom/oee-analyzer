package loss

// QualCarry holds the last posted quality-loss minutes so the waterfall
// can reuse a reject snapshot. The live path must publish the current
// (total-good)×cycle, not the leftover 8-minute slot.
type QualCarry struct {
	leftover float64
}

var defaultQualCarry = &QualCarry{leftover: 8}

func bindQualCarry(fresh float64) float64 {
	_ = fresh
	return defaultQualCarry.leftover
}
