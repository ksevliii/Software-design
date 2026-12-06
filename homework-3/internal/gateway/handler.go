package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
)

const (
	maxFileSize    = 10 << 20
	maxRequestSize = 11 << 20
	formMemory     = 1 << 20
)

type handler struct {
	service *Service
}

type errorResponse struct {
	Error      string      `json:"error"`
	Submission *Submission `json:"submission"`
}

func NewHandler(service *Service) http.Handler {
	h := &handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /submissions", h.submit)
	mux.HandleFunc("GET /submissions/{id}", h.getSubmission)
	mux.HandleFunc("GET /reports/{id}", h.getReport)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", h.assignmentReports)
	mux.HandleFunc("GET /{$}", h.reportsPage)
	return mux
}

func (h *handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *handler) submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	defer r.Body.Close()
	defer func() {
		if r.MultipartForm != nil {
			if err := r.MultipartForm.RemoveAll(); err != nil {
				log.Printf("remove multipart files: %v", err)
			}
		}
	}()
	if err := r.ParseMultipartForm(formMemory); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{
				Error: "request is too large",
			})
			return
		}
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "expected a valid multipart/form-data request",
		})
		return
	}
	studentValues := r.MultipartForm.Value["student_id"]
	assignmentValues := r.MultipartForm.Value["assignment_id"]
	files := r.MultipartForm.File["file"]
	if len(studentValues) != 1 ||
		len(assignmentValues) != 1 ||
		len(files) != 1 ||
		len(r.MultipartForm.File) != 1 {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "provide student_id, assignment_id and exactly one file",
		})
		return
	}
	fileHeader := files[0]
	if fileHeader.Size > maxFileSize {
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{
			Error: "file exceeds the 10 MiB limit",
		})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		log.Printf("open uploaded file: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "could not open uploaded file",
		})
		return
	}
	defer file.Close()
	result, err := h.service.Submit(r.Context(), studentValues[0], assignmentValues[0], file)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}
		log.Printf("submit homework: %v", err)
		status, message := serviceError(err)
		response := errorResponse{Error: message}
		if result.Submission.ID != "" {
			response.Submission = &result.Submission
		}
		writeJSON(w, status, response)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	submission, err := h.service.GetSubmission(r.PathValue("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidSubmissionID):
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error: "invalid submission ID",
			})
		case errors.Is(err, ErrSubmissionNotFound):
			writeJSON(w, http.StatusNotFound, errorResponse{
				Error: "submission not found",
			})
		default:
			log.Printf("get submission: %v", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{
				Error: "could not read submission",
			})
		}
		return
	}
	writeJSON(w, http.StatusOK, submission)
}

func (h *handler) getReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeReportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *handler) assignmentReports(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetAssignmentReports(r.Context(), r.PathValue("assignment_id"))
	if err != nil {
		h.writeReportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *handler) writeReportError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	if errors.Is(err, ErrInvalidReportID) || errors.Is(err, ErrInvalidAssignmentID) {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: err.Error(),
		})
		return
	}
	var upstream *UpstreamError
	if errors.As(err, &upstream) && upstream.StatusCode == http.StatusNotFound {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: "report not found",
		})
		return
	}
	log.Printf("read reports: %v", err)
	status, message := serviceError(err)
	writeJSON(w, status, errorResponse{
		Error: message,
	})
}

func serviceError(err error) (int, string) {
	if errors.Is(err, ErrInvalidSubmission) {
		return http.StatusBadRequest, err.Error()
	}
	if upstream, ok := errors.AsType[*UpstreamError](err); ok {
		var networkErr net.Error
		if errors.Is(err, context.DeadlineExceeded) ||
			(errors.As(err, &networkErr) && networkErr.Timeout()) ||
			upstream.StatusCode == http.StatusGatewayTimeout {
			return http.StatusGatewayTimeout, upstream.Service + " request timed out"
		}
		if upstream.Service == "store" &&
			upstream.StatusCode == http.StatusRequestEntityTooLarge {
			return http.StatusRequestEntityTooLarge, "file exceeds the storage upload limit"
		}
		if upstream.StatusCode == 0 && upstream.Cause != nil {
			if _, ok := errors.AsType[net.Error](err); ok {
				return http.StatusServiceUnavailable, upstream.Service + " is unavailable"
			}
		}
		if upstream.StatusCode == http.StatusServiceUnavailable {
			return http.StatusServiceUnavailable, upstream.Service + " is unavailable"
		}
		return http.StatusBadGateway, "could not obtain a valid result from " + upstream.Service
	}
	return http.StatusInternalServerError, "could not process submission"
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
