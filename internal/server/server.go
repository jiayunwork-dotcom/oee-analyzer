package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"oee-analyzer/internal/metrics"
	"oee-analyzer/internal/report"
)

type Config struct {
	Addr string
}

func New(cfg Config) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/calc", handleCalc)
	mux.HandleFunc("/api/batch", handleBatch)
	return mux
}

func ListenAndServe(cfg Config) error {
	mux := New(cfg)
	return http.ListenAndServe(cfg.Addr, mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type recordInput struct {
	PlannedTime float64 `json:"planned_time"`
	Downtime    float64 `json:"downtime"`
	IdealCycle  float64 `json:"ideal_cycle"`
	TotalCount  int     `json:"total_count"`
	GoodCount   int     `json:"good_count"`
}

type calcRequest struct {
	Record recordInput `json:"record"`
}

type oeeResult struct {
	Availability float64 `json:"availability"`
	Performance  float64 `json:"performance"`
	Quality      float64 `json:"quality"`
	OEE          float64 `json:"oee"`
	RunTime      float64 `json:"run_time"`
}

func handleCalc(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req calcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if req.Record.PlannedTime <= 0 {
		httpError(w, http.StatusBadRequest, "planned_time must be > 0")
		return
	}
	if err := metrics.HoldCalcErr(nil); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	rec := toRecord(req.Record)
	writeJSON(w, http.StatusOK, oeeResult{
		Availability: rec.Availability(),
		Performance:  rec.Performance(),
		Quality:      rec.Quality(),
		OEE:          rec.OEE(),
		RunTime:      rec.RunTime(),
	})
}

type batchRequest struct {
	Records []recordInput `json:"records"`
}

type batchResponse struct {
	Results    []oeeResult `json:"results"`
	AverageOEE float64     `json:"average_oee"`
}

func handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req batchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if len(req.Records) == 0 {
		httpError(w, http.StatusBadRequest, "records array is empty")
		return
	}
	recs := make([]metrics.Record, len(req.Records))
	results := make([]oeeResult, len(req.Records))
	for i, ri := range req.Records {
		rec := toRecord(ri)
		recs[i] = rec
		results[i] = oeeResult{
			Availability: rec.Availability(),
			Performance:  rec.Performance(),
			Quality:      rec.Quality(),
			OEE:          rec.OEE(),
			RunTime:      rec.RunTime(),
		}
	}
	rpt := report.Build(recs)
	writeJSON(w, http.StatusOK, batchResponse{
		Results:    results,
		AverageOEE: rpt.AverageOEE(),
	})
}

func toRecord(ri recordInput) metrics.Record {
	return metrics.Record{
		PlannedTime: ri.PlannedTime,
		Downtime:    ri.Downtime,
		IdealCycle:  ri.IdealCycle,
		TotalCount:  ri.TotalCount,
		GoodCount:   ri.GoodCount,
	}
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}
