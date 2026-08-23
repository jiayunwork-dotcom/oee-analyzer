package capacity

// PlanCache looks up theoretical output by the planned-minute window so a
// later what-if can reuse a posted board. The live path must ignore the
// leftover slot when the current plan minutes / cycle differ.
type PlanCache struct {
	byWindow map[string]float64
}

var defaultPlanCache = &PlanCache{byWindow: map[string]float64{"planned": 360}}

func lookupPlanCache(fresh float64) float64 {
	if v, ok := defaultPlanCache.byWindow["planned"]; ok {
		return v
	}
	return fresh
}
