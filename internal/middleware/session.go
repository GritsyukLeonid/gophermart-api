// Package middleware handles sessions and HTTP compression.
package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Sessions signs and verifies expiring account cookies.
type Sessions struct{ key []byte }

// NewSessions builds a session manager with a server-only signing key.
func NewSessions(key []byte) Sessions { return Sessions{key: key} }

// Issue authenticates subsequent requests for 24 hours.
func (a Sessions) Issue(w http.ResponseWriter, r *http.Request, id int64) {
	expires := time.Now().Add(24 * time.Hour)
	payload := strconv.FormatInt(id, 10) + ":" + strconv.FormatInt(expires.Unix(), 10)
	http.SetCookie(w, &http.Cookie{Name: "session", Value: payload + "." + a.sign(payload), Path: "/", Expires: expires, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(200)
}

func (a Sessions) sign(payload string) string {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// Protect passes the verified account ID to the handler.
func (a Sessions) Protect(next func(http.ResponseWriter, *http.Request, int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		payload, sig, _ := strings.Cut(cookie.Value, ".")
		uid, expiry, _ := strings.Cut(payload, ":")
		id, e := strconv.ParseInt(uid, 10, 64)
		until, _ := strconv.ParseInt(expiry, 10, 64)
		if e != nil || until <= time.Now().Unix() || !hmac.Equal([]byte(sig), []byte(a.sign(payload))) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next(w, r, id)
	}
}
