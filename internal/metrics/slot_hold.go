package metrics

var livePlans = []float64{200.0}

func HoldAvailPlan(v float64) float64 {
	out := livePlans[0]
	next := make([]float64, len(livePlans)+1)
	copy(next, livePlans)
	next[len(livePlans)] = v
	livePlans = next
	return out
}
