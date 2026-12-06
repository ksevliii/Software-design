package store

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
)

const maxArtifactSize = 10 << 20

type handler struct {
	storage *Storage
}

func NewHandler(storage *Storage) http.Handler {
	h := &handler{storage: storage}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /artifacts", h.upload)
	mux.HandleFunc("GET /artifacts/{id}", h.download)
	return mux
}

func (h *handler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxArtifactSize)
	defer r.Body.Close()
	artifact, err := h.storage.Save(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
				"error": "artifact exceeds the limit",
			})
			return
		}
		log.Printf("save artifact: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "could not save artifact",
		})
		return
	}
	writeJSON(w, http.StatusCreated, artifact)
}

func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	file, err := h.storage.Open(id)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidArtifactID):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid artifact ID",
			})
		case errors.Is(err, os.ErrNotExist):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "artifact not found",
			})
		default:
			log.Printf("open artifact %q: %v", id, err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "could not read artifact",
			})
		}
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		log.Printf("read artifact metadata %q: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "could not read artifact metadata",
		})
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+id+`.bin"`)
	http.ServeContent(w, r, id+".bin", info.ModTime(), file)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
