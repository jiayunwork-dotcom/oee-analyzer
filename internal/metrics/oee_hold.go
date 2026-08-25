package metrics

var liveOEE = 0.45

func HoldOEELive(v float64) float64 {
	out := liveOEE
	liveOEE = v
	return out
}
