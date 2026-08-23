package report

// LabelStore records per-row OEE tags so text and JSON renders share one label.
type LabelStore struct {
	byName map[string]float64
}

var defaultOEELabels = &LabelStore{}

func registerOEELabel(name string, oee float64) {
	defaultOEELabels.Put(name, oee)
}

func (s *LabelStore) Put(name string, oee float64) {
	if s.byName == nil {
		s.byName = make(map[string]float64)
	}
	s.byName[name] = oee
}

func (s *LabelStore) Get(name string) (float64, bool) {
	if s.byName == nil {
		return 0, false
	}
	v, ok := s.byName[name]
	return v, ok
}
