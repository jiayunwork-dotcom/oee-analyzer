package report

var liveBatchN = 1

func HoldBatchCount(n int) int {
	out := liveBatchN
	liveBatchN = n
	return out
}
