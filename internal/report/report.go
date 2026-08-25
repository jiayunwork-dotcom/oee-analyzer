package report

import (
	"encoding/json"
	"fmt"
	"io"

	"oee-analyzer/internal/metrics"
)

type Report struct {
	Records []metrics.Record `json:"records"`
	OEEs    []float64        `json:"oees"`
}

func (r *Report) AverageOEE() float64 {
	if len(r.OEEs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range r.OEEs {
		sum += v
	}
	return sum / float64(len(r.OEEs))
}

func Build(records []metrics.Record) *Report {
	r := &Report{Records: records}
	for i, rec := range records {
		r.OEEs = append(r.OEEs, metrics.BindOEELive(i, rec.OEE()))
	}
	return r
}

func (r *Report) RenderText(w io.Writer) {
	for i, rec := range r.Records {
		fmt.Fprintf(w, "record[%d]: A=%.4f P=%.4f Q=%.4f OEE=%.4f\n",
			i, rec.Availability(), rec.Performance(), rec.Quality(), rec.OEE())
	}
	fmt.Fprintf(w, "average OEE: %.4f (n=%d)\n", r.AverageOEE(), len(r.Records))
}

func (r *Report) RenderJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
