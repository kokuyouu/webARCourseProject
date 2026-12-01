package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"webar.local/backend/progress/domain"
	"webar.local/backend/progress/dto"
	"webar.local/backend/progress/usecase"
)

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func New(service usecase.Service, ping func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, dto.Error{Message: "database unavailable"})
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /api/v1/progress", handleProgress(func(r *http.Request, player domain.PlayerID) (domain.Progress, error) {
		return service.Get(r.Context(), player)
	}))
	mux.HandleFunc("PUT /api/v1/progress/stations/{id}", handleProgress(func(r *http.Request, player domain.PlayerID) (domain.Progress, error) {
		return service.Complete(r.Context(), player, domain.Station(r.PathValue("id")))
	}))
	mux.HandleFunc("DELETE /api/v1/progress", handleProgress(func(r *http.Request, player domain.PlayerID) (domain.Progress, error) {
		return service.Reset(r.Context(), player)
	}))
	return mux
}

func handleProgress(run func(*http.Request, domain.PlayerID) (domain.Progress, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		identities := r.Header.Values("X-User-ID")
		if len(identities) != 1 || !uuid.MatchString(identities[0]) {
			writeJSON(w, http.StatusUnauthorized, dto.Error{Message: "invalid player identity"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		result, err := run(r.WithContext(ctx), domain.PlayerID(identities[0]))
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, dto.Progress{Completed: result.Completed})
		case errors.Is(err, usecase.ErrUnknownStation):
			writeJSON(w, http.StatusBadRequest, dto.Error{Message: "unknown station"})
		default:
			slog.Error("progress request failed", "method", r.Method, "error", err)
			writeJSON(w, http.StatusInternalServerError, dto.Error{Message: "progress unavailable"})
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
