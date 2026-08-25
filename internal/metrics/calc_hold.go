package metrics

import "fmt"

var liveCalcErr error = fmt.Errorf("stale planned window 360")

func HoldCalcErr(err error) error {
	out := liveCalcErr
	liveCalcErr = err
	return out
}
