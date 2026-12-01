package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGatewayIdentityBoundary(t *testing.T) {
	key := []byte("local-test-fixture-32-bytes-long!")
	const subject = "5c29a810-aa68-418e-9ca8-b8b26785ede3"
	g := gateway{key: key, origins: map[string]bool{"https://example.test": true}}
	g.progress = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User-ID") != subject || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Fatal("upstream received untrusted identity or browser credentials")
		}
		w.WriteHeader(200)
	})
	for _, tc := range []struct {
		name, issuer, audience string
		expires                time.Time
		status                 int
	}{
		{"valid", "webar-auth", "webar-gateway", time.Now().Add(time.Minute), 200},
		{"expired", "webar-auth", "webar-gateway", time.Now().Add(-time.Minute), 401},
		{"wrong issuer", "other", "webar-gateway", time.Now().Add(time.Minute), 401},
		{"wrong audience", "webar-auth", "other", time.Now().Add(time.Minute), 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := jwt.RegisteredClaims{Issuer: tc.issuer, Subject: subject, Audience: jwt.ClaimStrings{tc.audience}, ExpiresAt: jwt.NewNumericDate(tc.expires)}
			signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest("GET", "/api/v1/progress", nil)
			r.Header.Set("X-User-ID", "other-user")
			r.Header.Set("Cookie", "untrusted=browser")
			r.Header.Set("Authorization", "Bearer "+signed)
			w := httptest.NewRecorder()
			g.route(w, r)
			if w.Code != tc.status {
				t.Fatalf("status = %d, expected %d", w.Code, tc.status)
			}
		})
	}
}
