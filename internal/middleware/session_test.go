package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSession(t *testing.T) {
	s := NewSessions([]byte("test"))
	w := httptest.NewRecorder()
	s.Issue(w, httptest.NewRequest("POST", "https://example.org/", nil), 42)
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || !c.Secure {
		t.Fatal("unsafe cookie")
	}
	h := s.Protect(func(w http.ResponseWriter, r *http.Request, id int64) {
		if id != 42 {
			t.Fatal(id)
		}
		w.WriteHeader(204)
	})
	for value, want := range map[string]int{"": 401, c.Value: 204, c.Value + "x": 401, "42:1." + s.sign("42:1"): 401} {
		r := httptest.NewRequest("GET", "/", nil)
		if value != "" {
			r.AddCookie(&http.Cookie{Name: c.Name, Value: value})
		}
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != want {
			t.Fatal(w.Code, want)
		}
	}
}

func TestCompression(t *testing.T) {
	h := Requests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil || string(b) != "{}" {
			t.Fatal(err)
		}
		WriteJSON(w, r, b)
	}))
	for _, encoding := range []string{"gzip", "identity"} {
		var buf bytes.Buffer
		z := gzip.NewWriter(&buf)
		z.Write([]byte("{}"))
		z.Close()
		r := httptest.NewRequest("POST", "/", &buf)
		r.Header.Set("Content-Encoding", "gzip")
		r.Header.Set("Accept-Encoding", encoding)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if encoding == "gzip" {
			if w.Header().Get("Content-Encoding") != "gzip" {
				t.Fatal(w.Header())
			}
		} else if w.Body.String() != "{}" {
			t.Fatal(w.Body)
		}
	}
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("Content-Encoding", "gzip")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
