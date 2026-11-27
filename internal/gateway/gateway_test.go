package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMultipartUploadIsAuthenticatedAndScoped(t *testing.T) {
	c, _ := Parse("owner", "https://library.test", "https://auth.test", "https://portal.test")
	h := c.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			w.WriteHeader(413)
			return
		}
		w.WriteHeader(204)
	}))
	for _, tc := range []struct {
		path, user, origin, media string
		want                      int
	}{
		{"/api/v1/manage/uploads", "", c.Origin, "multipart/form-data; boundary=test", 401},
		{"/api/v1/manage/uploads", "owner", "https://wrong.test", "multipart/form-data; boundary=test", 403},
		{"/api/v1/manage/uploads", "owner", c.Origin, "application/json", 415},
		{"/api/v1/manage/uploads", "owner", c.Origin, "multipart/form-data; boundary=test", 204},
		{"/api/v1/books/42/cover", "", c.Origin, "multipart/form-data; boundary=test", 401},
		{"/api/v1/books/42/cover", "owner", "https://wrong.test", "multipart/form-data; boundary=test", 403},
		{"/api/v1/books/42/cover", "owner", c.Origin, "application/json", 415},
		{"/api/v1/books/42/cover", "owner", c.Origin, "multipart/form-data; boundary=test", 204},
		{"/api/v1/manage/jobs", "owner", c.Origin, "multipart/form-data; boundary=test", 415},
		{"/api/v1/manage/jobs", "owner", c.Origin, "application/json", 413},
	} {
		r := httptest.NewRequest("POST", tc.path, strings.NewReader(strings.Repeat("a", 2<<20)))
		r.Header.Set("Remote-User", tc.user)
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", tc.media)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("%s %s %s: %d %s", tc.path, tc.user, tc.origin, w.Code, w.Body.String())
		}
	}
}

func TestGatewayContract(t *testing.T) {
	c, err := Parse("owner", "https://library.example.test", "https://auth.example.test", "https://portal.example.test")
	if err != nil {
		t.Fatal(err)
	}
	h := c.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, tc := range []struct {
		name, user, method, origin, media string
		status                            int
	}{
		{"anonymous", "", "GET", "", "", 401},
		{"wrong user", "stranger", "GET", "", "", 403},
		{"trusted", "owner", "GET", "", "", 204},
		{"missing origin", "owner", "POST", "", "application/json", 403},
		{"sibling subdomain", "owner", "PUT", "https://blog.example.test", "application/json", 403},
		{"bad media", "owner", "POST", c.Origin, "text/plain", 415},
		{"missing media", "owner", "DELETE", c.Origin, "", 415},
		{"write", "owner", "PUT", c.Origin, "application/json; charset=utf-8", 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/api/v1/me", nil)
			if tc.user != "" {
				r.Header.Set("Remote-User", tc.user)
			}
			r.Header.Set("X-Forwarded-User", "owner")
			r.Header.Set("Cookie", "retired-session=owner")
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Content-Type", tc.media)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
		})
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Add("Remote-User", "owner")
	r.Header.Add("Remote-User", "owner")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	(Config{}).Wrap(h).ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}

func TestConfigRejectsInvalidOrigins(t *testing.T) {
	for _, origin := range []string{"", "http://library.test", "https://user:pass@library.test", "https://library.test/path", "https://library.test/?x=y", "https://library.test/#x", "https://library.test/?"} {
		if _, err := Parse("owner", origin, "https://auth.test", "https://portal.test"); err == nil {
			t.Fatalf("accepted %q", origin)
		}
		if _, err := Parse("owner", "https://library.test", "https://auth.test", origin); err == nil || !strings.Contains(err.Error(), "PORTAL_PUBLIC_URL") {
			t.Fatalf("portal origin %q: %v", origin, err)
		}
	}
}

func TestPortalOriginIsIndependent(t *testing.T) {
	c, err := Parse("owner", "https://books.test", "https://login.test", "https://HOME.test/")
	if err != nil {
		t.Fatal(err)
	}
	if c.PortalOrigin != "https://home.test" || c.AuthOrigin != "https://login.test" {
		t.Fatalf("portal/auth origins: %+v", c)
	}
}
