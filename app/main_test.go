package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHubAndAdminThemeFlow(t *testing.T) {
	themes := newThemeStore()
	h := buildHandler(themes)

	// 1. Public hub renders default theme cleanly (no ZgotmplZ)
	req := httptest.NewRequest(http.MethodGet, "http://edge.jordan-lenchitz.org/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("hub GET / status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "ZgotmplZ") {
		t.Fatalf("hub HTML contains ZgotmplZ")
	}
	if !strings.Contains(body, "--bg: #0d1117;") {
		t.Fatalf("expected default github-dark bg in hub HTML")
	}

	// 2. Public host cannot mutate /theme
	form := url.Values{"palette": {"nord"}, "font": {"mono"}, "accent": {"emerald"}}
	req = httptest.NewRequest(http.MethodPost, "http://edge.jordan-lenchitz.org/theme", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("public POST /theme status = %d, want 403", rec.Code)
	}

	// 3. Admin host renders admin control panel cleanly (no ZgotmplZ)
	req = httptest.NewRequest(http.MethodGet, "http://admin.jordan-lenchitz.org/", nil)
	req.Header.Set("Cf-Access-Authenticated-User-Email", "jordan@example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin GET / status = %d, want 200", rec.Code)
	}
	adminBody := rec.Body.String()
	if strings.Contains(adminBody, "ZgotmplZ") {
		t.Fatalf("admin HTML contains ZgotmplZ")
	}
	if !strings.Contains(adminBody, "edge-k3s admin") || !strings.Contains(adminBody, "jordan@example.com") {
		t.Fatalf("expected admin heading and user email in admin HTML")
	}

	// 4. Admin POST /theme updates live hub theme
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cf-Access-Authenticated-User-Email", "jordan@example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/?saved=1" {
		t.Fatalf("admin POST /theme = %d (%s), want 303 (/?saved=1)", rec.Code, rec.Header().Get("Location"))
	}

	// 5. Public hub now reflects Nord + Mono + Emerald live
	req = httptest.NewRequest(http.MethodGet, "http://k3s.jordan-lenchitz.org/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("hub GET / after update status = %d, want 200", rec.Code)
	}
	updatedBody := rec.Body.String()
	if !strings.Contains(updatedBody, "--bg: #2e3440;") {
		t.Fatalf("expected nord bg (#2e3440) in hub HTML")
	}
	if !strings.Contains(updatedBody, "--link: #3fb950;") {
		t.Fatalf("expected emerald accent (#3fb950) in hub HTML")
	}
	if !strings.Contains(updatedBody, "ui-monospace") {
		t.Fatalf("expected monospace font stack in hub HTML")
	}

	// 6. /meta exposes active theme state
	req = httptest.NewRequest(http.MethodGet, "http://edge.jordan-lenchitz.org/meta", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var meta metaPayload
	if err := json.NewDecoder(rec.Body).Decode(&meta); err != nil {
		t.Fatalf("decode /meta: %v", err)
	}
	if meta.Theme.Palette != "nord" || meta.Theme.Font != "mono" || meta.Theme.Accent != "emerald" || meta.Theme.UpdatedBy != "jordan@example.com" {
		t.Fatalf("unexpected meta.Theme: %+v", meta.Theme)
	}

	// 7. Admin POST /theme/reset restores defaults
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme/reset", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/?reset=1" {
		t.Fatalf("admin POST /theme/reset = %d, want 303", rec.Code)
	}
	if got := themes.get(); got.Palette != "github-dark" || got.Font != "garamond" || got.Accent != "default" {
		t.Fatalf("unexpected theme after reset: %+v", got)
	}
}
