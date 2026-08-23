package parse

import (
	"fmt"

	"oee-analyzer/internal/metrics"
)

// HoldReject is returned when the import hold still carries a leftover
// workshop OEE snapshot and refuses to publish the freshly parsed rows.
type HoldReject struct {
	LeftoverOEE float64
}

func (e HoldReject) Error() string {
	return fmt.Sprintf("hold rejected: leftover oee %.3f", e.LeftoverOEE)
}

func wrapHold(recs []metrics.Record, err error) ([]metrics.Record, error) {
	if err != nil {
		return recs, err
	}
	return nil, HoldReject{LeftoverOEE: 0.318}
}
