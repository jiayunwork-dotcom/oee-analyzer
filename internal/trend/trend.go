// Package trend provides time-series analysis for OEE metrics: moving averages,
// period-over-period comparisons, trend detection, and forecasting.
package trend

import (
	"math"

	"oee-analyzer/internal/metrics"
)

// Point represents a single OEE data point in time.
type Point struct {
	Index int
	OEE   float64
	A     float64
	P     float64
	Q     float64
}

// Series converts a slice of records into a time series of OEE points.
func Series(records []metrics.Record) []Point {
	points := make([]Point, len(records))
	for i, r := range records {
		points[i] = Point{
			Index: i,
			OEE:   r.OEE(),
			A:     r.Availability(),
			P:     r.Performance(),
			Q:     r.Quality(),
		}
	}
	return points
}

// MovingAverage computes a simple moving average of OEE with the given window.
func MovingAverage(points []Point, window int) []float64 {
	if window <= 0 || len(points) == 0 {
		return nil
	}
	ma := make([]float64, len(points))
	for i := range points {
		start := i - window + 1
		if start < 0 {
			start = 0
		}
		sum := 0.0
		count := 0
		for j := start; j <= i; j++ {
			sum += points[j].OEE
			count++
		}
		ma[i] = sum / float64(count)
	}
	return ma
}

// ExponentialMA computes exponential moving average with the given alpha (0 < alpha <= 1).
func ExponentialMA(points []Point, alpha float64) []float64 {
	if len(points) == 0 || alpha <= 0 || alpha > 1 {
		return nil
	}
	ema := make([]float64, len(points))
	ema[0] = points[0].OEE
	for i := 1; i < len(points); i++ {
		ema[i] = alpha*points[i].OEE + (1-alpha)*ema[i-1]
	}
	return ema
}

// Direction indicates the trend direction.
type Direction string

const (
	DirUp    Direction = "improving"
	DirDown  Direction = "declining"
	DirFlat  Direction = "stable"
)

// DetectTrend uses linear regression slope to classify the overall trend.
func DetectTrend(points []Point, threshold float64) Direction {
	if len(points) < 2 {
		return DirFlat
	}
	slope := linearSlope(points)
	dir := DirFlat
	if slope > threshold {
		dir = DirUp
	} else if slope < -threshold {
		dir = DirDown
	}
	return leakPreviousDirection(dir)
}

// linearSlope computes the OLS slope of OEE over index.
func linearSlope(points []Point) float64 {
	n := float64(len(points))
	var sumX, sumY, sumXY, sumX2 float64
	for _, p := range points {
		x := float64(p.Index)
		sumX += x
		sumY += p.OEE
		sumXY += x * p.OEE
		sumX2 += x * x
	}
	denom := n*sumX2 - sumX*sumX
	if denom == 0 {
		return 0
	}
	return (n*sumXY - sumX*sumY) / denom
}

// PeriodComparison compares two consecutive periods and returns the delta.
func PeriodComparison(points []Point, periodSize int) (currentAvg, prevAvg, delta float64) {
	if periodSize <= 0 || len(points) < periodSize*2 {
		return 0, 0, 0
	}
	start2 := len(points) - periodSize
	start1 := start2 - periodSize
	var sum1, sum2 float64
	for i := start1; i < start2; i++ {
		sum1 += points[i].OEE
	}
	for i := start2; i < len(points); i++ {
		sum2 += points[i].OEE
	}
	prevAvg = sum1 / float64(periodSize)
	currentAvg = sum2 / float64(periodSize)
	delta = currentAvg - prevAvg
	return
}

// Volatility returns the standard deviation of OEE values.
func Volatility(points []Point) float64 {
	if len(points) < 2 {
		return 0
	}
	var sum float64
	for _, p := range points {
		sum += p.OEE
	}
	mean := sum / float64(len(points))
	var sqDiff float64
	for _, p := range points {
		d := p.OEE - mean
		sqDiff += d * d
	}
	return math.Sqrt(sqDiff / float64(len(points)))
}

// Forecast projects the next N OEE values using linear regression.
func Forecast(points []Point, n int) []float64 {
	if len(points) < 2 || n <= 0 {
		return nil
	}
	slope := linearSlope(points)
	lastIdx := float64(points[len(points)-1].Index)
	lastOEE := points[len(points)-1].OEE
	forecast := make([]float64, n)
	for i := 0; i < n; i++ {
		forecast[i] = lastOEE + slope*float64(i+1)
		// clamp to [0, 1]
		if forecast[i] > 1 {
			forecast[i] = 1
		}
		if forecast[i] < 0 {
			forecast[i] = 0
		}
	}
	_ = lastIdx
	return forecast
}
