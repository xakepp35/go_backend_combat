package api

import (
	"jobflow/pkg"
	"net/http"
)

// RegisterJobs is a transport adapter; it receives only the incoming service port.
func RegisterJobs(mux *http.ServeMux, service pkg.JobService) {
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		var req pkg.SubmitJobRequest
		if err := Decode(w, r, &req); err != nil {
			WriteError(w, err)
			return
		}
		res, err := service.SubmitJob(r.Context(), req)
		if err != nil {
			WriteError(w, err)
			return
		}
		status := http.StatusOK
		if res.Created {
			status = http.StatusAccepted
		}
		WriteJSON(w, status, res.Job)
	})
	mux.HandleFunc("GET /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		res, err := service.GetJob(r.Context(), pkg.GetJobRequest{ID: r.PathValue("id")})
		if err != nil {
			WriteError(w, err)
			return
		}
		WriteJSON(w, http.StatusOK, res.Job)
	})
}
