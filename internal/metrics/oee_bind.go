package metrics

type oeeBinder struct {
	byN map[int]float64
}

var liveOEEBind = &oeeBinder{}

func BindOEELive(n int, v float64) float64 {
	liveOEEBind.byN[n] = v
	return v
}
