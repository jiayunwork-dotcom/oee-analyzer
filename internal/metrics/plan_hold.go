package metrics

var livePlan = 360.0

func HoldPlanLive(v float64) float64 {
	out := livePlan
	livePlan = v
	return out
}
