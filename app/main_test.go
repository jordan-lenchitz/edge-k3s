package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHubAndAdminThemeFlow(t *testing.T) {
	themes := newThemeStore()
	factor := newFactorWorker()
	defer factor.stop()
	h := buildHandler(themes, factor, nil)

	// 1. Public hub renders default theme cleanly (no ZgotmplZ), loads EB Garamond webfont, factorizer OFF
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
	if !strings.Contains(body, "fonts.googleapis.com/css2?family=EB&#43;Garamond") && !strings.Contains(body, "fonts.googleapis.com/css2?family=EB+Garamond") {
		t.Fatalf("expected EB Garamond Google Font link in default hub HTML, got head: %.450s", body)
	}
	if strings.Contains(body, "live semiprime factorization") {
		t.Fatalf("factorizer should be OFF by default on hub")
	}
	if strings.Contains(body, "(0 inbound ports)") {
		t.Fatalf("expected (0 inbound ports) to be removed from hub heading")
	}
	for _, want := range []string{"stdlib-only go static binary", "Intel Broadwell", "satisfiesPzi=true", "SUSPEND_SAFE_FPR", "(apps · private IP 127.0.0.1)"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected %q in hub HTML", want)
		}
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

	// 3. Admin host renders admin control panel cleanly (no ZgotmplZ) with all Google Fonts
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
	if !strings.Contains(adminBody, "fonts.googleapis.com/css2?") || !strings.Contains(adminBody, "Garamond") || !strings.Contains(adminBody, "Playfair") || !strings.Contains(adminBody, "JetBrains") {
		t.Fatalf("expected Google Fonts bundle in admin HTML")
	}

	// 4. Admin POST /theme updates live hub theme (including new personalization options + custom hex)
	fullForm := url.Values{
		"form_full":      {"1"},
		"palette":        {"catppuccin-mocha"},
		"font":           {"georgia"},
		"accent":         {"custom"},
		"custom_accent":  {"#ff55aa"},
		"width":          {"wide"},
		"scale":          {"comfortable"},
		"panel_style":    {"card"},
		"texture":        {"dots"},
		"heading_style":  {"italic"},
		"link_style":     {"dotted"},
		"status_banner":  {"<tinkering on k3s>"},
		"custom_tagline": {"custom edge tagline"},
		"hide_how":       {"1"},
	}
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme", strings.NewReader(fullForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cf-Access-Authenticated-User-Email", "jordan@example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/?saved=1" {
		t.Fatalf("admin POST /theme = %d (%s), want 303 (/?saved=1)", rec.Code, rec.Header().Get("Location"))
	}

	// 5. Public hub reflects all updated settings live
	req = httptest.NewRequest(http.MethodGet, "http://k3s.jordan-lenchitz.org/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("hub GET / after update status = %d, want 200", rec.Code)
	}
	updatedBody := rec.Body.String()
	for _, want := range []string{
		"--bg: #1e1e2e;",
		"--link: #ff55aa;",
		"--max-width: 820px;",
		"--font-size: 1.20rem;",
		"panel-card texture-dots hstyle-italic lstyle-dotted",
		"&lt;tinkering on k3s&gt;",
		"custom edge tagline",
	} {
		if !strings.Contains(updatedBody, want) {
			t.Fatalf("expected %q in updated hub HTML", want)
		}
	}
	if strings.Contains(updatedBody, "fonts.googleapis.com") {
		t.Fatalf("georgia font should not load Google Fonts stylesheet")
	}
	if strings.Contains(updatedBody, "how this page reached you") {
		t.Fatalf("expected hide_how to hide 0-ports section")
	}

	// 6. Invalid custom hex is rejected with 400
	badHex := url.Values{"accent": {"custom"}, "custom_accent": {"not-a-hex"}}
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme", strings.NewReader(badHex.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid hex status = %d, want 400", rec.Code)
	}

	// 7. /meta exposes active theme state
	req = httptest.NewRequest(http.MethodGet, "http://edge.jordan-lenchitz.org/meta", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var meta metaPayload
	if err := json.NewDecoder(rec.Body).Decode(&meta); err != nil {
		t.Fatalf("decode /meta: %v", err)
	}
	if meta.Theme.Palette != "catppuccin-mocha" || meta.Theme.Font != "georgia" || meta.Theme.Accent != "custom" || meta.Theme.CustomAccent != "#ff55aa" || meta.Theme.UpdatedBy != "jordan@example.com" {
		t.Fatalf("unexpected meta.Theme: %+v", meta.Theme)
	}

	// 8. Admin POST /theme/reset restores defaults
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme/reset", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/?reset=1" {
		t.Fatalf("admin POST /theme/reset = %d, want 303", rec.Code)
	}
	if got := themes.get(); got.Palette != "github-dark" || got.Font != "garamond" || got.Accent != "default" || got.FactorizerEnabled {
		t.Fatalf("unexpected theme after reset: %+v", got)
	}
}

func TestBrentFactorAndWorkerLifecycle(t *testing.T) {
	// Direct correctness check on a 56-bit semiprime
	p := big.NewInt(268435399)
	q := big.NewInt(268435459)
	n := new(big.Int).Mul(p, q)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	f, iters, ok := brentFactor(ctx, n, nil)
	if !ok || f == nil {
		t.Fatalf("brentFactor failed to factor %s", n.String())
	}
	other := new(big.Int).Quo(n, f)
	if new(big.Int).Mul(f, other).Cmp(n) != 0 || f.Cmp(big.NewInt(1)) <= 0 || other.Cmp(big.NewInt(1)) <= 0 {
		t.Fatalf("invalid factors %s * %s != %s", f.String(), other.String(), n.String())
	}
	if iters == 0 {
		t.Fatalf("expected non-zero iterations")
	}

	// Worker lifecycle via HTTP admin toggle & /factor endpoint
	themes := newThemeStore()
	factor := newFactorWorker()
	defer factor.stop()
	h := buildHandler(themes, factor, nil)

	// OFF by default
	req := httptest.NewRequest(http.MethodGet, "http://edge.jordan-lenchitz.org/factor", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var snap factorSnapshot
	if err := json.NewDecoder(rec.Body).Decode(&snap); err != nil {
		t.Fatalf("decode /factor: %v", err)
	}
	if snap.Enabled || snap.Status != "off" {
		t.Fatalf("expected factorizer off initially, got %+v", snap)
	}

	// Toggle ON (chill difficulty) via admin POST /theme
	form := url.Values{
		"form_full":             {"1"},
		"factorizer_enabled":    {"1"},
		"factorizer_difficulty": {"chill"},
		"factorizer_placement":  {"top"},
	}
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("enable factorizer POST status = %d, want 303", rec.Code)
	}

	// Hub HTML should now show the factorizer section
	req = httptest.NewRequest(http.MethodGet, "http://edge.jordan-lenchitz.org/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "live semiprime factorization") {
		t.Fatalf("expected live semiprime factorization section in hub HTML when enabled")
	}

	// Wait briefly for worker to start thinking or solve
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		snap = factor.snapshot()
		if snap.Enabled && snap.N != "" && (snap.Status == "thinking" || snap.Status == "solved") {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !snap.Enabled || snap.N == "" {
		t.Fatalf("expected factorizer to be active with a semiprime, got %+v", snap)
	}

	// Reset stops factorizer cleanly
	req = httptest.NewRequest(http.MethodPost, "http://admin.jordan-lenchitz.org/theme/reset", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("reset status = %d, want 303", rec.Code)
	}
	snap = factor.snapshot()
	if snap.Enabled || snap.Status != "off" {
		t.Fatalf("expected factorizer stopped after reset, got %+v", snap)
	}
}

func signTestJWT(t *testing.T, priv *rsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()
	hdrJSON, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": kid, "typ": "JWT"})
	claimsJSON, _ := json.Marshal(claims)
	signingInput := base64.RawURLEncoding.EncodeToString(hdrJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign jwt: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestAdminJWTVerification(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	const kid = "test-kid-1"
	const aud = "test-aud-tag"
	const issuer = "https://team.cloudflareaccess.com"

	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{
				{
					"kid": kid,
					"kty": "RSA",
					"alg": "RS256",
					"use": "sig",
					"n":   base64.RawURLEncoding.EncodeToString(priv.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(priv.E)).Bytes()),
				},
			},
		})
	}))
	defer jwksSrv.Close()

	verifier := &cfAccessVerifier{
		issuer:   issuer,
		jwksURL:  jwksSrv.URL,
		audience: aud,
		client:   jwksSrv.Client(),
		keys:     make(map[string]*rsa.PublicKey),
	}
	h := buildHandler(newThemeStore(), nil, verifier)

	// Missing header -> 401
	req := httptest.NewRequest(http.MethodGet, "http://admin.jordan-lenchitz.org/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing jwt status = %d, want 401", rec.Code)
	}

	// Wrong audience -> 401
	badAud := signTestJWT(t, priv, kid, map[string]any{
		"aud":   []string{"other-aud"},
		"iss":   issuer,
		"email": "jordan@example.com",
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	req = httptest.NewRequest(http.MethodGet, "http://admin.jordan-lenchitz.org/", nil)
	req.Header.Set("Cf-Access-Jwt-Assertion", badAud)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong aud jwt status = %d, want 401", rec.Code)
	}

	// Expired -> 401
	expired := signTestJWT(t, priv, kid, map[string]any{
		"aud":   []string{aud},
		"iss":   issuer,
		"email": "jordan@example.com",
		"exp":   time.Now().Add(-5 * time.Minute).Unix(),
	})
	req = httptest.NewRequest(http.MethodGet, "http://admin.jordan-lenchitz.org/", nil)
	req.Header.Set("Cf-Access-Jwt-Assertion", expired)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired jwt status = %d, want 401", rec.Code)
	}

	// Valid JWT -> 200 + jwt verified badge + email from JWT
	valid := signTestJWT(t, priv, kid, map[string]any{
		"aud":   []string{aud},
		"iss":   issuer,
		"email": "verified@jordan-lenchitz.org",
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	req = httptest.NewRequest(http.MethodGet, "http://admin.jordan-lenchitz.org/", nil)
	req.Header.Set("Cf-Access-Jwt-Assertion", valid)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid jwt status = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "verified@jordan-lenchitz.org · jwt verified") {
		t.Fatalf("expected verified email + jwt verified badge in admin HTML")
	}
}

func hexLuminance(t *testing.T, hexStr string) float64 {
	t.Helper()
	s := strings.TrimPrefix(hexStr, "#")
	if len(s) != 6 {
		t.Fatalf("invalid hex color %q", hexStr)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		t.Fatalf("parse hex %q: %v", hexStr, err)
	}
	lin := func(c uint64) float64 {
		f := float64(c) / 255.0
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	r := lin((v >> 16) & 0xff)
	g := lin((v >> 8) & 0xff)
	b := lin(v & 0xff)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func contrastRatio(t *testing.T, c1, c2 string) float64 {
	t.Helper()
	l1 := hexLuminance(t, c1)
	l2 := hexLuminance(t, c2)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestPaletteWCAGContrast(t *testing.T) {
	seen := make(map[string]bool)
	for _, p := range palettes {
		if seen[p.ID] {
			t.Fatalf("duplicate palette ID %q", p.ID)
		}
		seen[p.ID] = true

		check := func(name, fg, bg string, min float64) {
			t.Helper()
			if r := contrastRatio(t, fg, bg); r < min {
				t.Errorf("palette %q (%s): %s (%s) on %s contrast = %.2f:1, want >= %.1f:1",
					p.ID, p.Group, name, fg, bg, r, min)
			}
		}

		// WCAG AAA (7:1) for all primary text on Bg and Surface
		check("Fg/Bg", p.Fg, p.Bg, 7.0)
		check("Heading/Bg", p.Heading, p.Bg, 7.0)
		check("BodyList/Bg", p.BodyList, p.Bg, 7.0)
		check("Trace/Bg", p.Trace, p.Bg, 7.0)
		check("Fg/Surface", p.Fg, p.Surface, 7.0)

		// WCAG AA (4.5:1) for secondary text and links
		check("Muted/Bg", p.Muted, p.Bg, 4.5)
		check("Subtle/Bg", p.Subtle, p.Bg, 4.5)
		linkMin := 4.5
		if p.Group == "dark-roygbiv" || p.Group == "light-roygbiv" {
			linkMin = 7.0
		}
		if p.Group == "high-contrast" {
			check("Fg/Bg (HC)", p.Fg, p.Bg, 15.0)
			check("Muted/Bg (HC)", p.Muted, p.Bg, 10.0)
			linkMin = 9.0
		}
		check("Link/Bg", p.Link, p.Bg, linkMin)
	}
}
