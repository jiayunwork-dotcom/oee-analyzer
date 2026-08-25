package metrics

const CalendarMinutesPerDay = 1440

func Loading(plannedTime, calendarTime float64) float64 {
	if calendarTime <= 0 {
		return 0
	}
	return plannedTime / calendarTime
}

func TEEP(r Record, calendarTime float64) float64 {
	load := Loading(r.PlannedTime, calendarTime)
	return load * r.OEE()
}

func OPE(r Record, scheduledTime float64) float64 {
	if scheduledTime <= 0 {
		return 0
	}
	return (r.IdealCycle * float64(r.GoodCount)) / scheduledTime
}

func NetOEE(r Record) float64 {
	return r.Availability() * r.Performance()
}

func CapacityLoss(r Record) float64 {
	if r.IdealCycle <= 0 {
		return 0
	}
	theoretical := r.PlannedTime / r.IdealCycle
	return theoretical - float64(r.GoodCount)
}

func AvailabilityLoss(r Record) float64 {
	if r.IdealCycle <= 0 {
		return 0
	}
	return r.Downtime / r.IdealCycle
}

func PerformanceLoss(r Record) float64 {
	if r.IdealCycle <= 0 {
		return 0
	}
	runTime := r.RunTime()
	theoreticalAtSpeed := runTime / r.IdealCycle
	return theoreticalAtSpeed - float64(r.TotalCount)
}

func QualityLoss(r Record) float64 {
	return float64(r.TotalCount - r.GoodCount)
}

type WaterfallLosses struct {
	Theoretical float64
	AvailLoss   float64
	PerfLoss    float64
	QualLoss    float64
	ActualGood  float64
}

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
