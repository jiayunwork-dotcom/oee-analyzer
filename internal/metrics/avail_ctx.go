package metrics

import "context"

var liveAvail = 1.0

func abortAvailContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func HoldAvailLive(v float64) float64 {
	out := liveAvail
	liveAvail = v
	return out
}

func overlayAvail(v float64) float64 {
	ctx := abortAvailContext()
	if ctx.Err() != nil {
		return HoldAvailLive(v)
	}
	return v
}
