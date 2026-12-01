package transport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"time"

	"webar.local/backend/auth/domain"
	"webar.local/backend/auth/dto"
	"webar.local/backend/auth/usecase"
)

const (
	authPath   = "/api/v1/auth"
	cookieName = "refresh_token"
)

type Handler struct {
	Auth         *usecase.Auth
	CookieSecure bool
	RefreshTTL   time.Duration
	Ready        func(context.Context) error
}

func (h Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("POST "+authPath+"/register", h.withCredentials(http.StatusCreated, h.Auth.Register))
	mux.HandleFunc("POST "+authPath+"/login", h.withCredentials(http.StatusOK, h.Auth.Login))
	mux.HandleFunc("POST "+authPath+"/refresh", h.refresh)
	mux.HandleFunc("POST "+authPath+"/logout", h.logout)
	return mux
}

func (h Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.Ready(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, dto.ErrorResponse{Error: "auth dependencies unavailable"})
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h Handler) withCredentials(status int, operation func(context.Context, string, string) (usecase.Session, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		credentials, err := readCredentials(w, r)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, dto.ErrorResponse{Error: "expected a JSON object with username and password"})
			return
		}
		session, err := operation(r.Context(), credentials.Username, credentials.Password)
		if err != nil {
			writeAuthError(w, err)
			return
		}
		h.respondSession(w, status, session)
	}
}

func (h Handler) refresh(w http.ResponseWriter, r *http.Request) {
	session, err := h.Auth.Refresh(r.Context(), refreshCookie(r))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.respondSession(w, http.StatusOK, session)
}

func (h Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.Auth.Logout(r.Context(), refreshCookie(r)); err != nil {
		writeAuthError(w, err)
		return
	}
	http.SetCookie(w, h.cookie(""))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) respondSession(w http.ResponseWriter, status int, session usecase.Session) {
	http.SetCookie(w, h.cookie(session.RefreshToken))
	writeJSON(w, status, dto.AuthResponse{AccessToken: session.AccessToken, Username: session.Username})
}

func (h Handler) cookie(value string) *http.Cookie {
	sameSite := http.SameSiteLaxMode
	if h.CookieSecure {
		sameSite = http.SameSiteNoneMode
	}
	cookie := &http.Cookie{
		Name:        cookieName,
		Value:       value,
		Path:        authPath,
		MaxAge:      int(h.RefreshTTL / time.Second),
		Secure:      h.CookieSecure,
		HttpOnly:    true,
		SameSite:    sameSite,
		Partitioned: h.CookieSecure,
	}
	if value == "" {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(0, 0).UTC()
	}
	return cookie
}

func refreshCookie(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func readCredentials(w http.ResponseWriter, r *http.Request) (dto.Credentials, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return dto.Credentials{}, errors.New("invalid request content type")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	var credentials dto.Credentials
	if err := decoder.Decode(&credentials); err != nil {
		return dto.Credentials{}, err
	}
	if !errors.Is(decoder.Decode(new(json.RawMessage)), io.EOF) {
		return dto.Credentials{}, errors.New("expected exactly one JSON object")
	}
	return credentials, nil
}

func writeAuthError(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "internal server error"
	switch {
	case errors.Is(err, usecase.ErrInvalidUsername), errors.Is(err, usecase.ErrInvalidPassword):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, usecase.ErrInvalidCredentials), errors.Is(err, domain.ErrSession):
		status, message = http.StatusUnauthorized, err.Error()
	case errors.Is(err, domain.ErrUsernameTaken):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, usecase.ErrSignInRequired):
		log.Printf("register session: %v", err)
		status, message = http.StatusServiceUnavailable, usecase.ErrSignInRequired.Error()
	default:
		log.Printf("auth request: %v", err)
	}
	writeJSON(w, status, dto.ErrorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
