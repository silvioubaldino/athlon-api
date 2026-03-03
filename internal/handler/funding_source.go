package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/org/athlon/internal/model"
	"github.com/org/athlon/internal/service"
)

// FundingSourceHandler handles HTTP requests for funding sources.
type FundingSourceHandler struct {
	svc *service.FundingSourceService
}

// NewFundingSourceHandler creates a new FundingSourceHandler.
func NewFundingSourceHandler(svc *service.FundingSourceService) *FundingSourceHandler {
	return &FundingSourceHandler{svc: svc}
}

// Router returns a Chi router with all funding source routes.
func (h *FundingSourceHandler) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.GetByID)
	r.Patch("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	r.Get("/{id}/projects", h.ListProjects)
	return r
}

func (h *FundingSourceHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, items)
}

func (h *FundingSourceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFundingSourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := h.svc.Create(r.Context(), req)
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusCreated, result)
}

func (h *FundingSourceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	result, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, result)
}

func (h *FundingSourceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req model.UpdateFundingSourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, result)
}

func (h *FundingSourceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *FundingSourceHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	items, err := h.svc.ListProjects(r.Context(), id)
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, items)
}
