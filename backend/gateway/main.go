package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

//go:embed spec/openapi.json
var openAPI []byte

//go:embed spec/index.html
var docsPage []byte

var userIDPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

type gateway struct {
	auth, progress http.Handler
	key            []byte
	origins        map[string]bool
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func proxy(target string) http.Handler {
	upstream, err := url.Parse(target)
	if err != nil || upstream.Host == "" || upstream.Scheme != "http" {
		log.Fatal("invalid internal upstream address")
	}
	return &httputil.ReverseProxy{
		Rewrite:      func(req *httputil.ProxyRequest) { req.SetURL(upstream) },
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { fail(w, 502, "Service unavailable") },
	}
}

func (g gateway) userID(header string) (string, error) {
	fields := strings.Fields(header)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return "", errors.New("missing bearer token")
	}
	claims := new(jwt.RegisteredClaims)
	token, err := jwt.ParseWithClaims(fields[1], claims, func(_ *jwt.Token) (any, error) { return g.key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer("webar-auth"), jwt.WithAudience("webar-gateway"))
	if err != nil || !token.Valid || !userIDPattern.MatchString(claims.Subject) {
		return "", errors.New("invalid access token")
	}
	return claims.Subject, nil
}

func (g gateway) route(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Header.Del("X-User-ID")
	origin := r.Header.Get("Origin")
	if origin != "" && !g.origins[origin] {
		fail(w, 403, "Origin not allowed")
		return
	}
	w.Header().Add("Vary", "Origin")
	if origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	path := r.URL.Path
	if path == "/healthz" && r.Method == http.MethodGet {
		w.WriteHeader(http.StatusOK)
		return
	}
	if path == "/openapi.json" && r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(openAPI)
		return
	}
	if path == "/docs" && r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(docsPage)
		return
	}
	switch path {
	case "/api/v1/auth/register", "/api/v1/auth/login", "/api/v1/auth/refresh", "/api/v1/auth/logout":
		if r.Method != http.MethodPost {
			fail(w, 405, "Use POST")
			return
		}
		if origin == "" && (path == "/api/v1/auth/refresh" || path == "/api/v1/auth/logout") {
			fail(w, 403, "Origin required")
			return
		}
		r.Header.Del("Authorization")
		if path == "/api/v1/auth/register" || path == "/api/v1/auth/login" {
			r.Header.Del("Cookie")
		}
		g.auth.ServeHTTP(w, r)
	default:
		station := strings.TrimPrefix(path, "/api/v1/progress/stations/")
		isStation := station != path && station != "" && !strings.Contains(station, "/")
		if path != "/api/v1/progress" && !isStation {
			fail(w, 404, "Unknown route")
			return
		}
		if isStation && r.Method != http.MethodPut || !isStation && r.Method != http.MethodGet && r.Method != http.MethodDelete {
			fail(w, 405, "Unsupported method")
			return
		}
		id, err := g.userID(r.Header.Get("Authorization"))
		if err != nil {
			fail(w, 401, "Invalid or expired access token")
			return
		}
		r.Header.Set("X-User-ID", id)
		r.Header.Del("Authorization")
		r.Header.Del("Cookie")
		g.progress.ServeHTTP(w, r)
	}
}

func originSet(config string) (map[string]bool, error) {
	result := make(map[string]bool)
	for _, item := range strings.Split(config, ",") {
		item = strings.TrimSpace(item)
		u, err := url.Parse(item)
		if err != nil || u.User != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") || strings.Contains(item, "*") {
			return nil, errors.New("ALLOWED_ORIGINS must contain exact origins without paths")
		}
		result[item] = true
	}
	return result, nil
}
func main() {
	key := []byte(os.Getenv("JWT_SECRET"))
	if len(key) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}
	origins, err := originSet(os.Getenv("ALLOWED_ORIGINS"))
	if err != nil {
		log.Fatal(err)
	}
	g := gateway{auth: proxy(os.Getenv("AUTH_URL")), progress: proxy(os.Getenv("PROGRESS_URL")), key: key, origins: origins}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := http.Server{Addr: addr, Handler: http.HandlerFunc(g.route), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
