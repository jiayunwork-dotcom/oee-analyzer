package trend

// Comparison holds the result of comparing two periods.
type Comparison struct {
	PeriodA    float64 // avg OEE of period A
	PeriodB    float64 // avg OEE of period B
	Delta      float64 // B - A (positive = improvement)
	DeltaPct   float64 // percentage change
	Improved   bool
}

// Compare computes the difference between two period averages.
func Compare(avgA, avgB float64) Comparison {
	c := Comparison{
		PeriodA: avgA,
		PeriodB: avgB,
		Delta:   avgB - avgA,
	}
	if avgA > 0 {
		c.DeltaPct = c.Delta / avgA * 100
	}
	c.Improved = c.Delta > 0
	return c
}

// WeekOverWeek computes weekly OEE averages from a point series.
func WeekOverWeek(points []Point, pointsPerWeek int) []float64 {
	if pointsPerWeek <= 0 || len(points) == 0 {
		return nil
	}
	var weeks []float64
	for i := 0; i < len(points); i += pointsPerWeek {
		end := i + pointsPerWeek
		if end > len(points) {
			end = len(points)
		}
		sum := 0.0
		for j := i; j < end; j++ {
			sum += points[j].OEE
		}
		weeks = append(weeks, sum/float64(end-i))
	}
	return weeks
}

// ConsecutiveDecline returns the longest run of declining OEE values.
func ConsecutiveDecline(points []Point) int {
	maxRun := 0
	current := 0
	for i := 1; i < len(points); i++ {
		if points[i].OEE < points[i-1].OEE {
			current++
			if current > maxRun {
				maxRun = current
			}
		} else {
			current = 0
		}
	}
	return maxRun
}

// ConsecutiveImprovement returns the longest run of improving OEE values.
func ConsecutiveImprovement(points []Point) int {
	maxRun := 0
	current := 0
	for i := 1; i < len(points); i++ {
		if points[i].OEE > points[i-1].OEE {
			current++
			if current > maxRun {
				maxRun = current
			}
		} else {
			current = 0
		}
	}
	return maxRun
}

// BestPeriod returns the index of the point with highest OEE.
func BestPeriod(points []Point) int {
	if len(points) == 0 {
		return -1
	}
	best := 0
	for i, p := range points {
		if p.OEE > points[best].OEE {
			best = i
		}
	}
	return best
}

// WorstPeriod returns the index of the point with lowest OEE.
func WorstPeriod(points []Point) int {
	if len(points) == 0 {
		return -1
	}
	worst := 0
	for i, p := range points {
		if p.OEE < points[worst].OEE {
			worst = i
		}
	}
	return worst
}
