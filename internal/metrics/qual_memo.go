package metrics

type qualBinder struct {
	byTotal map[int]float64
}

var liveQual = &qualBinder{}

func bindQualLive(total int, v float64) float64 {
	liveQual.byTotal[total] = v
	return v
}
