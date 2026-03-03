package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/org/athlon/internal/middleware"
	"github.com/org/athlon/internal/model"
	"github.com/org/athlon/internal/service"
)

// MediaHandler handles HTTP requests for media items.
type MediaHandler struct {
	svc *service.MediaService
}

// NewMediaHandler creates a new MediaHandler.
func NewMediaHandler(svc *service.MediaService) *MediaHandler {
	return &MediaHandler{svc: svc}
}

// Router returns a Chi router with all media routes.
// IMPORTANT: /classification/next is registered before /{id} to prevent
// Chi from matching "classification" as an ID.
func (h *MediaHandler) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/classification/next", h.GetNextUnclassified)
	r.Post("/batch", h.BatchCreate)
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.GetByID)
	r.Patch("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	return r
}

func (h *MediaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.MediaCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	user, _ := middleware.GetUser(r.Context())
	userUID := ""
	if user != nil {
		userUID = user.UID
	}

	result, err := h.svc.Create(r.Context(), req, userUID)
	if err != nil {
		var dupErr *service.DuplicateMediaError
		if errors.As(err, &dupErr) {
			RespondError(w, http.StatusConflict, "duplicate media", map[string]string{"existing_id": dupErr.ExistingID})
			return
		}
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusCreated, result)
}

func (h *MediaHandler) List(w http.ResponseWriter, r *http.Request) {
	params := parseMediaListParams(r)
	result, err := h.svc.List(r.Context(), params)
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, result)
}

func (h *MediaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	result, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, result)
}

func (h *MediaHandler) GetNextUnclassified(w http.ResponseWriter, r *http.Request) {
	result, err := h.svc.GetNextUnclassified(r.Context())
	if err != nil {
		mapError(w, err)
		return
	}
	RespondJSON(w, http.StatusOK, result)
}

func (h *MediaHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req model.MediaUpdateRequest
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

func (h *MediaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *MediaHandler) BatchCreate(w http.ResponseWriter, r *http.Request) {
	var req model.MediaBatchCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(req.Items) > 50 {
		RespondError(w, http.StatusBadRequest, "batch size exceeds maximum of 50 items")
		return
	}

	user, _ := middleware.GetUser(r.Context())
	userUID := ""
	if user != nil {
		userUID = user.UID
	}

	result := h.svc.BatchCreate(r.Context(), req.Items, userUID)
	RespondJSON(w, http.StatusOK, result)
}

// parseMediaListParams parses query parameters into MediaListParams.
func parseMediaListParams(r *http.Request) model.MediaListParams {
	q := r.URL.Query()
	params := model.MediaListParams{
		Q:       q.Get("q"),
		OrderBy: q.Get("order_by"),
	}

	params.FundingSourceIDs = parseIDList(q, "funding_source_ids")
	params.ProjectIDs = parseIDList(q, "project_ids")
	params.SportIDs = parseIDList(q, "sport_ids")
	params.AthleteIDs = parseIDList(q, "athlete_ids")
	params.EventIDs = parseIDList(q, "event_ids")

	if df := q.Get("date_from"); df != "" {
		params.DateFrom = &df
	}
	if dt := q.Get("date_to"); dt != "" {
		params.DateTo = &dt
	}

	if classifiedStr := q.Get("classified"); classifiedStr != "" {
		v := classifiedStr == "true"
		params.Classified = &v
	}

	if pageStr := q.Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			params.Page = page
		}
	}
	if pageSizeStr := q.Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 {
			params.PageSize = pageSize
		}
	}

	return params
}

// parseIDList parses comma-separated or repeated query param values into a slice.
func parseIDList(q url.Values, key string) []string {
	values := q[key] // handles repeated params like ?ids=x&ids=y
	var result []string
	for _, v := range values {
		// each value may also be comma-separated
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				result = append(result, part)
			}
		}
	}
	return result
}
