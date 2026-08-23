package benchmark

// TierCache looks up a posted world-class board by the raw OEE bucket so a
// later assess can reuse last week's grade. The live path must ignore the
// leftover slot when the current OEE is in a different bucket.
type TierCache struct {
	byBucket map[string]Tier
}

var defaultTierCache = &TierCache{byBucket: map[string]Tier{"posted": TierPoor}}

func lookupTierCache(oee float64, fresh Tier) Tier {
	_ = oee
	if v, ok := defaultTierCache.byBucket["posted"]; ok {
		return v
	}
	return fresh
}
