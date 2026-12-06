package analyze

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
)

const maxAnalysisRequestSize = 64 << 10

type handler struct {
	service *Service
}

func NewHandler(service *Service) http.Handler {
	h := &handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /reports", h.createReport)
	mux.HandleFunc("GET /reports/{id}", h.getReport)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", h.assignmentReports)
	return mux
}

func (h *handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *handler) createReport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAnalysisRequestSize)
	defer r.Body.Close()
	content, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeError(w, http.StatusRequestEntityTooLarge, "request is too large")
			return
		}
		writeError(w, http.StatusBadRequest, "could not read request body")
		return
	}
	var request AnalysisRequest
	if err := json.Unmarshal(content, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	report, err := h.service.Analyze(r.Context(), request)
	if err != nil {
		var networkErr net.Error
		switch {
		case errors.Is(err, ErrInvalidAnalysisRequest):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrArtifactNotFound):
			writeError(w, http.StatusNotFound, "artifact not found")
		case errors.Is(err, context.DeadlineExceeded) ||
			(errors.As(err, &networkErr) && networkErr.Timeout()):
			writeError(w, http.StatusGatewayTimeout, "store request timed out")
		case errors.Is(err, context.Canceled):
			return
		case errors.Is(err, ErrStoreUnavailable):
			writeError(w, http.StatusServiceUnavailable, "store is unavailable")
		case errors.Is(err, ErrArtifactTooLarge):
			writeError(w, http.StatusRequestEntityTooLarge, "artifact is too large")
		default:
			log.Printf("analyze artifact: %v", err)
			writeError(w, http.StatusInternalServerError, "could not create report")
		}
		return
	}
	writeJSON(w, http.StatusCreated, report)
}

func (h *handler) getReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.PathValue("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidReportID):
			writeError(w, http.StatusBadRequest, "invalid report ID")
		case errors.Is(err, ErrReportNotFound):
			writeError(w, http.StatusNotFound, "report not found")
		default:
			log.Printf("get report: %v", err)
			writeError(w, http.StatusInternalServerError, "could not read report")
		}
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *handler) assignmentReports(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetAssignmentReports(
		r.PathValue("assignment_id"),
	)
	if err != nil {
		if errors.Is(err, ErrInvalidAssignmentID) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("get assignment reports: %v", err)
		writeError(w, http.StatusInternalServerError, "could not read assignment reports")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
