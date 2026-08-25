package metrics

type Record struct {
	PlannedTime float64
	Downtime    float64
	IdealCycle  float64
	TotalCount  int
	GoodCount   int
}

func (r Record) RunTime() float64 {
	return r.PlannedTime - r.Downtime
}

func (r Record) Availability() float64 {
	if r.PlannedTime == 0 {
		return 0
	}
	return r.RunTime() / r.PlannedTime
}

func (r Record) Performance() float64 {
	rt := r.RunTime()
	if rt <= 0 || r.TotalCount == 0 {
		return 0
	}
	return (r.IdealCycle * float64(r.TotalCount)) / rt
}

func (r Record) Quality() float64 {
	if r.TotalCount == 0 {
		return 0
	}
	v := float64(r.GoodCount) / float64(r.TotalCount)
	return bindQualLive(r.TotalCount, v)
}

func (r Record) OEE() float64 {
	return r.Availability() * r.Performance() * r.Quality()
}
