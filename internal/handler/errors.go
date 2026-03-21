package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/org/athlon/internal/repository"
)

// mapError maps known sentinel errors to HTTP status codes and writes the response.
func mapError(w http.ResponseWriter, err error) {
	slog.Error("internal server error", "error", err.Error())
	switch {
	case errors.Is(err, repository.ErrNotFound):
		RespondError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repository.ErrDuplicate):
		RespondError(w, http.StatusConflict, err.Error())
	case errors.Is(err, repository.ErrValidation):
		RespondError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repository.ErrBusinessRule):
		RespondError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		RespondError(w, http.StatusInternalServerError, "internal server error")
	}
}
