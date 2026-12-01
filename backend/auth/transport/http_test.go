package transport

import (
	"net/http"
	"testing"
	"time"
)

func TestSessionCookie(t *testing.T) {
	for _, secure := range []bool{false, true} {
		h := Handler{CookieSecure: secure, RefreshTTL: 30 * time.Minute}
		cookie := h.cookie("token")
		expectedMode := http.SameSiteLaxMode
		if secure {
			expectedMode = http.SameSiteNoneMode
		}
		if cookie.Path != authPath || cookie.Name != cookieName || !cookie.HttpOnly ||
			cookie.Secure != secure || cookie.Partitioned != secure || cookie.SameSite != expectedMode ||
			cookie.MaxAge != 1800 {
			t.Fatalf("unexpected refresh cookie in secure=%v mode: %v", secure, cookie)
		}
		expired := h.cookie("")
		if expired.Path != cookie.Path || expired.Name != cookie.Name || expired.Partitioned != cookie.Partitioned ||
			expired.MaxAge != -1 || !expired.Expires.Before(time.Now()) {
			t.Fatalf("logout did not expire the refresh cookie in secure=%v mode", secure)
		}
	}
}
