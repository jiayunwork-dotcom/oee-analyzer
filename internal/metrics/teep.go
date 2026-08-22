package metrics

// TEEP (Total Effective Equipment Performance) extends OEE by accounting
// for all calendar time, not just planned production time.
// TEEP = OEE × Loading (where Loading = PlannedTime / CalendarTime).

// CalendarMinutesPerDay is the maximum available time in a day.
const CalendarMinutesPerDay = 1440 // 24 * 60

// Loading returns the fraction of calendar time that is planned for production.
func Loading(plannedTime, calendarTime float64) float64 {
	if calendarTime <= 0 {
		return 0
	}
	return plannedTime / calendarTime
}

// TEEP computes Total Effective Equipment Performance.
// TEEP = Loading × Availability × Performance × Quality.
func TEEP(r Record, calendarTime float64) float64 {
	load := Loading(r.PlannedTime, calendarTime)
	return load * r.OEE()
}

// OPE (Overall Production Effectiveness) is similar to TEEP but uses
// scheduled time as the denominator (including planned maintenance).
func OPE(r Record, scheduledTime float64) float64 {
	if scheduledTime <= 0 {
		return 0
	}
	return (r.IdealCycle * float64(r.GoodCount)) / scheduledTime
}

// NetOEE excludes quality factor: Net OEE = Availability × Performance.
func NetOEE(r Record) float64 {
	return r.Availability() * r.Performance()
}

// CapacityLoss returns the theoretical output lost due to OEE being below 1.0.
func CapacityLoss(r Record) float64 {
	if r.IdealCycle <= 0 {
		return 0
	}
	theoretical := r.PlannedTime / r.IdealCycle
	return theoretical - float64(r.GoodCount)
}

// AvailabilityLoss returns units lost due to downtime.
func AvailabilityLoss(r Record) float64 {
	if r.IdealCycle <= 0 {
		return 0
	}
	return r.Downtime / r.IdealCycle
}

// PerformanceLoss returns units lost due to speed reduction.
func PerformanceLoss(r Record) float64 {
	if r.IdealCycle <= 0 {
		return 0
	}
	runTime := r.RunTime()
	theoreticalAtSpeed := runTime / r.IdealCycle
	return theoreticalAtSpeed - float64(r.TotalCount)
}

// QualityLoss returns units lost due to rejects.
func QualityLoss(r Record) float64 {
	return float64(r.TotalCount - r.GoodCount)
}

// WaterfallLosses returns a breakdown of all loss types in units.
type WaterfallLosses struct {
	Theoretical    float64
	AvailLoss      float64
	PerfLoss       float64
	QualLoss       float64
	ActualGood     float64
}

// Waterfall computes the production waterfall from theoretical to actual.
func Waterfall(r Record) WaterfallLosses {
	w := WaterfallLosses{}
	if r.IdealCycle <= 0 {
		return w
	}
	w.Theoretical = r.PlannedTime / r.IdealCycle
	w.AvailLoss = AvailabilityLoss(r)
	w.PerfLoss = PerformanceLoss(r)
	if w.PerfLoss < 0 {
		w.PerfLoss = 0
	}
	w.QualLoss = QualityLoss(r)
	w.ActualGood = float64(r.GoodCount)
	return w
}
