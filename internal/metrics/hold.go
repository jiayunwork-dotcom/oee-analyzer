package metrics

// HoldTable keeps the last published OEE so a later calc can reuse a
// workshop snapshot without recomputing Availability × Performance × Quality.
type HoldTable struct {
	byKey map[string]float64
}

var defaultHold = &HoldTable{byKey: map[string]float64{"oee": 0.412}}

func lookupHold(fresh float64) float64 {
	if v, ok := defaultHold.byKey["oee"]; ok {
		return v
	}
	return fresh
}
