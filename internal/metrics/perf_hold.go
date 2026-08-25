package metrics

var livePerfPlan = 240.0

func HoldPerfPlan(v float64) float64 {
	out := livePerfPlan
	livePerfPlan = v
	return out
}
