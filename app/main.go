package main

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	startedAt  = time.Now()
	reqCounter atomic.Uint64
	pageTmpl   = template.Must(template.New("index").Parse(indexHTML))
	adminTmpl  = template.Must(template.New("admin").Parse(adminHTML))
	selfInfo   binaryInfo
)

type themePalette struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	ColorScheme string `json:"color_scheme"`
	Bg          string `json:"bg"`
	Fg          string `json:"fg"`
	Heading     string `json:"heading"`
	Muted       string `json:"muted"`
	Subtle      string `json:"subtle"`
	BodyList    string `json:"body_list"`
	Link        string `json:"link"`
	Border      string `json:"border"`
	Divider     string `json:"divider"`
	Trace       string `json:"trace"`
}

func (p themePalette) SwatchCSS() template.CSS {
	return template.CSS(fmt.Sprintf("background:%s; box-shadow: inset -9px 0 0 %s;", p.Bg, p.Link))
}

type themeFont struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Stack string `json:"stack"`
}

func (f themeFont) FontCSS() template.CSS {
	return template.CSS("font-family:" + f.Stack)
}

type themeAccent struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
}

func (a themeAccent) SwatchCSS() template.CSS {
	if a.Color == "" {
		return template.CSS("background:linear-gradient(135deg,#79c0ff,#5eead4);")
	}
	return template.CSS("background:" + a.Color + ";")
}

type themeState struct {
	Palette   string `json:"palette"`
	Font      string `json:"font"`
	Accent    string `json:"accent"`
	UpdatedAt string `json:"updated_at,omitempty"`
	UpdatedBy string `json:"updated_by,omitempty"`
}

type resolvedTheme struct {
	State       themeState
	ColorScheme template.CSS
	Bg          template.CSS
	Fg          template.CSS
	Heading     template.CSS
	Muted       template.CSS
	Subtle      template.CSS
	BodyList    template.CSS
	Link        template.CSS
	Border      template.CSS
	Divider     template.CSS
	Trace       template.CSS
	FontStack   template.CSS
}

var (
	palettes = []themePalette{
		{
			ID:          "github-dark",
			Label:       "GitHub Dark",
			ColorScheme: "dark",
			Bg:          "#0d1117",
			Fg:          "#d0d7de",
			Heading:     "#f0f6fc",
			Muted:       "#9aa4b0",
			Subtle:      "#8b949e",
			BodyList:    "#b1bac4",
			Link:        "#79c0ff",
			Border:      "#262c36",
			Divider:     "#21262d",
			Trace:       "#e6edf3",
		},
		{
			ID:          "slate-light",
			Label:       "Slate Light",
			ColorScheme: "light",
			Bg:          "#f8f9fa",
			Fg:          "#24292f",
			Heading:     "#1f2328",
			Muted:       "#57606a",
			Subtle:      "#6e7781",
			BodyList:    "#32383f",
			Link:        "#0969da",
			Border:      "#d0d7de",
			Divider:     "#d8dee4",
			Trace:       "#1f2328",
		},
		{
			ID:          "nord",
			Label:       "Nord",
			ColorScheme: "dark",
			Bg:          "#2e3440",
			Fg:          "#d8dee9",
			Heading:     "#eceff4",
			Muted:       "#a5b1c2",
			Subtle:      "#8899ad",
			BodyList:    "#cfd6e2",
			Link:        "#88c0d0",
			Border:      "#434c5e",
			Divider:     "#3b4252",
			Trace:       "#eceff4",
		},
		{
			ID:          "sepia",
			Label:       "Sepia Paper",
			ColorScheme: "light",
			Bg:          "#f4ecd8",
			Fg:          "#3b3026",
			Heading:     "#1f1812",
			Muted:       "#6b5a49",
			Subtle:      "#7d6b59",
			BodyList:    "#4a3c2f",
			Link:        "#8c4a27",
			Border:      "#d6c8ad",
			Divider:     "#dfd3bc",
			Trace:       "#2c2219",
		},
		{
			ID:          "forest",
			Label:       "Deep Forest",
			ColorScheme: "dark",
			Bg:          "#0c1411",
			Fg:          "#d2e0d9",
			Heading:     "#edf5f0",
			Muted:       "#8fa89c",
			Subtle:      "#748f82",
			BodyList:    "#b5c9bf",
			Link:        "#5eead4",
			Border:      "#1f332b",
			Divider:     "#182822",
			Trace:       "#e2f0e8",
		},
	}

	fonts = []themeFont{
		{
			ID:    "garamond",
			Label: "Garamond (Default)",
			Stack: `"EB Garamond", Garamond, "Adobe Garamond Pro", Georgia, "Times New Roman", serif`,
		},
		{
			ID:    "georgia",
			Label: "Georgia Serif",
			Stack: `Georgia, Cambria, "Times New Roman", Times, serif`,
		},
		{
			ID:    "sans",
			Label: "System Sans",
			Stack: `-apple-system, BlinkMacSystemFont, "Segoe UI", Inter, Helvetica, Arial, sans-serif`,
		},
		{
			ID:    "mono",
			Label: "Monospace",
			Stack: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace`,
		},
	}

	accents = []themeAccent{
		{ID: "default", Label: "Palette Default", Color: ""},
		{ID: "sky", Label: "Sky", Color: "#79c0ff"},
		{ID: "emerald", Label: "Emerald", Color: "#3fb950"},
		{ID: "amber", Label: "Amber", Color: "#d29922"},
		{ID: "rose", Label: "Rose", Color: "#f778ba"},
		{ID: "violet", Label: "Violet", Color: "#bc8cff"},
	}
)

type themeStore struct {
	mu    sync.RWMutex
	state themeState
}

func newThemeStore() *themeStore {
	return &themeStore{
		state: defaultThemeState(),
	}
}

func defaultThemeState() themeState {
	return themeState{
		Palette: "github-dark",
		Font:    "garamond",
		Accent:  "default",
	}
}

func findPalette(id string) (themePalette, bool) {
	for _, p := range palettes {
		if p.ID == id {
			return p, true
		}
	}
	return palettes[0], false
}

func findFont(id string) (themeFont, bool) {
	for _, f := range fonts {
		if f.ID == id {
			return f, true
		}
	}
	return fonts[0], false
}

func findAccent(id string) (themeAccent, bool) {
	for _, a := range accents {
		if a.ID == id {
			return a, true
		}
	}
	return accents[0], false
}

func (s *themeStore) get() themeState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *themeStore) resolve() resolvedTheme {
	st := s.get()
	p, _ := findPalette(st.Palette)
	f, _ := findFont(st.Font)
	a, _ := findAccent(st.Accent)
	link := p.Link
	if a.Color != "" {
		link = a.Color
	}
	return resolvedTheme{
		State:       st,
		ColorScheme: template.CSS(p.ColorScheme),
		Bg:          template.CSS(p.Bg),
		Fg:          template.CSS(p.Fg),
		Heading:     template.CSS(p.Heading),
		Muted:       template.CSS(p.Muted),
		Subtle:      template.CSS(p.Subtle),
		BodyList:    template.CSS(p.BodyList),
		Link:        template.CSS(link),
		Border:      template.CSS(p.Border),
		Divider:     template.CSS(p.Divider),
		Trace:       template.CSS(p.Trace),
		FontStack:   template.CSS(f.Stack),
	}
}

func (s *themeStore) update(paletteID, fontID, accentID, actor string) (themeState, error) {
	if _, ok := findPalette(paletteID); !ok {
		return themeState{}, fmt.Errorf("invalid palette %q", paletteID)
	}
	if _, ok := findFont(fontID); !ok {
		return themeState{}, fmt.Errorf("invalid font %q", fontID)
	}
	if _, ok := findAccent(accentID); !ok {
		return themeState{}, fmt.Errorf("invalid accent %q", accentID)
	}
	if actor == "" {
		actor = "admin"
	}

	next := themeState{
		Palette:   paletteID,
		Font:      fontID,
		Accent:    accentID,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		UpdatedBy: actor,
	}
	s.mu.Lock()
	s.state = next
	s.mu.Unlock()
	return next, nil
}

func (s *themeStore) reset(actor string) themeState {
	if actor == "" {
		actor = "admin"
	}
	next := defaultThemeState()
	next.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	next.UpdatedBy = actor
	s.mu.Lock()
	s.state = next
	s.mu.Unlock()
	return next
}

type binaryInfo struct {
	Path        string `json:"path"`
	SizeBytes   int64  `json:"size_bytes"`
	SizeHuman   string `json:"size_human"`
	SHA256Short string `json:"sha256_short"`
	GoVersion   string `json:"go_version"`
	GOOS        string `json:"goos"`
	GOARCH      string `json:"goarch"`
	CGOEnabled  string `json:"cgo_enabled"`
	VCSRevision string `json:"vcs_revision,omitempty"`
	VCSTime     string `json:"vcs_time,omitempty"`
}

type requestTrace struct {
	Host    string `json:"host"`
	Proto   string `json:"proto"`
	Country string `json:"country"`
	CFRay   string `json:"cf_ray"`
	Pop     string `json:"pop"`
}

type podIdentity struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	IP        string `json:"ip"`
	Node      string `json:"node"`
}

type cgroupStats struct {
	Available    bool    `json:"available"`
	CurrentBytes uint64  `json:"current_bytes,omitempty"`
	MaxBytes     uint64  `json:"max_bytes,omitempty"`
	Summary      string  `json:"summary"`
	UsagePct     float64 `json:"usage_pct,omitempty"`
}

type runtimeStats struct {
	Uptime         string      `json:"uptime"`
	UptimeSeconds  int64       `json:"uptime_seconds"`
	RequestsTotal  uint64      `json:"requests_total"`
	Goroutines     int         `json:"goroutines"`
	GCCycles       uint32      `json:"gc_cycles"`
	HeapAllocBytes uint64      `json:"heap_alloc_bytes"`
	HeapSysBytes   uint64      `json:"heap_sys_bytes"`
	HeapAllocHuman string      `json:"heap_alloc_human"`
	HeapSysHuman   string      `json:"heap_sys_human"`
	CgroupMemory   cgroupStats `json:"cgroup_memory"`
}

type metaPayload struct {
	Trace   requestTrace `json:"trace"`
	Pod     podIdentity  `json:"pod"`
	Runtime runtimeStats `json:"runtime"`
	Binary  binaryInfo   `json:"binary"`
	Theme   themeState   `json:"theme"`
}

type hubPageData struct {
	metaPayload
	Resolved resolvedTheme
}

type adminPageData struct {
	Pod         podIdentity
	Trace       requestTrace
	User        string
	JWTVerified bool
	Saved       bool
	Reset       bool
	Resolved    resolvedTheme
	Palettes    []themePalette
	Fonts       []themeFont
	Accents     []themeAccent
}

type cfAccessVerifier struct {
	issuer   string
	jwksURL  string
	audience string
	client   *http.Client

	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
}

func newCFAccessVerifier(teamDomain, aud string) *cfAccessVerifier {
	teamDomain = strings.TrimSpace(teamDomain)
	teamDomain = strings.TrimPrefix(teamDomain, "https://")
	teamDomain = strings.TrimPrefix(teamDomain, "http://")
	teamDomain = strings.TrimSuffix(teamDomain, "/")
	aud = strings.TrimSpace(aud)
	if teamDomain == "" || aud == "" {
		return nil
	}
	issuer := "https://" + teamDomain
	return &cfAccessVerifier{
		issuer:   issuer,
		jwksURL:  issuer + "/cdn-cgi/access/certs",
		audience: aud,
		client:   &http.Client{Timeout: 5 * time.Second},
		keys:     make(map[string]*rsa.PublicKey),
	}
}

func (v *cfAccessVerifier) fetchKeys(force bool) error {
	v.mu.RLock()
	fresh := !force && len(v.keys) > 0 && time.Since(v.fetchedAt) < time.Hour
	recentlyFetched := force && time.Since(v.fetchedAt) < 15*time.Second
	v.mu.RUnlock()
	if fresh || recentlyFetched {
		return nil
	}

	resp, err := v.client.Get(v.jwksURL)
	if err != nil {
		return fmt.Errorf("fetch jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks status %d", resp.StatusCode)
	}

	var body struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return fmt.Errorf("decode jwks: %w", err)
	}

	parsed := make(map[string]*rsa.PublicKey, len(body.Keys))
	for _, k := range body.Keys {
		if k.Kty != "RSA" || k.Kid == "" || k.N == "" || k.E == "" {
			continue
		}
		nb, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eb, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		eVal := 0
		for _, b := range eb {
			eVal = (eVal << 8) | int(b)
		}
		if eVal <= 0 {
			continue
		}
		parsed[k.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(nb),
			E: eVal,
		}
	}
	if len(parsed) == 0 {
		return errors.New("no valid RSA keys in jwks")
	}

	v.mu.Lock()
	v.keys = parsed
	v.fetchedAt = time.Now()
	v.mu.Unlock()
	return nil
}

func (v *cfAccessVerifier) getKey(kid string) (*rsa.PublicKey, error) {
	if err := v.fetchKeys(false); err != nil {
		return nil, err
	}
	v.mu.RLock()
	pub := v.keys[kid]
	v.mu.RUnlock()
	if pub != nil {
		return pub, nil
	}
	// Unknown kid: force refresh once in case Cloudflare rotated keys
	if err := v.fetchKeys(true); err != nil {
		return nil, err
	}
	v.mu.RLock()
	pub = v.keys[kid]
	v.mu.RUnlock()
	if pub == nil {
		return nil, fmt.Errorf("unknown jwk kid %q", kid)
	}
	return pub, nil
}

func (v *cfAccessVerifier) verifyRequest(r *http.Request) (string, error) {
	raw := strings.TrimSpace(r.Header.Get("Cf-Access-Jwt-Assertion"))
	if raw == "" {
		return "", errors.New("missing Cf-Access-Jwt-Assertion header")
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return "", errors.New("malformed jwt")
	}

	hdrBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("decode jwt header: %w", err)
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return "", fmt.Errorf("parse jwt header: %w", err)
	}
	if hdr.Alg != "RS256" || hdr.Kid == "" {
		return "", fmt.Errorf("unsupported jwt alg=%q kid=%q", hdr.Alg, hdr.Kid)
	}

	pub, err := v.getKey(hdr.Kid)
	if err != nil {
		return "", err
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", fmt.Errorf("decode jwt signature: %w", err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig); err != nil {
		return "", errors.New("invalid jwt signature")
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decode jwt claims: %w", err)
	}
	var claims struct {
		Aud   []string `json:"aud"`
		Email string   `json:"email"`
		Exp   int64    `json:"exp"`
		Nbf   int64    `json:"nbf"`
		Iss   string   `json:"iss"`
	}
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return "", fmt.Errorf("parse jwt claims: %w", err)
	}

	now := time.Now().Unix()
	const leeway = 60
	if claims.Exp == 0 || now > claims.Exp+leeway {
		return "", errors.New("jwt expired")
	}
	if claims.Nbf != 0 && now+leeway < claims.Nbf {
		return "", errors.New("jwt not yet valid")
	}
	if strings.TrimSuffix(claims.Iss, "/") != v.issuer {
		return "", fmt.Errorf("invalid jwt issuer %q", claims.Iss)
	}
	audOK := false
	for _, a := range claims.Aud {
		if a == v.audience {
			audOK = true
			break
		}
	}
	if !audOK {
		return "", errors.New("jwt audience mismatch")
	}

	if claims.Email != "" {
		return claims.Email, nil
	}
	return accessActor(r), nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func formatBytes(b uint64) string {
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.2f MiB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(b)/(1<<10))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func formatGoVersion(v string) string {
	if strings.HasPrefix(v, "go") && !strings.HasPrefix(v, "go ") {
		return "go " + strings.TrimPrefix(v, "go")
	}
	return v
}

func isAdminHost(r *http.Request) bool {
	host := strings.TrimSpace(r.Host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return strings.HasPrefix(host, "admin.")
}

func accessActor(r *http.Request) string {
	if email := strings.TrimSpace(r.Header.Get("Cf-Access-Authenticated-User-Email")); email != "" {
		return email
	}
	return "admin"
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json") ||
		strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

func inspectSelf() binaryInfo {
	info := binaryInfo{
		Path:        "/hub",
		SHA256Short: "unknown",
		GoVersion:   formatGoVersion(runtime.Version()),
		GOOS:        runtime.GOOS,
		GOARCH:      runtime.GOARCH,
		CGOEnabled:  "unknown",
	}

	if exe, err := os.Executable(); err == nil && exe != "" {
		info.Path = exe
		if f, err := os.Open(exe); err == nil {
			defer f.Close()
			if st, err := f.Stat(); err == nil {
				info.SizeBytes = st.Size()
				info.SizeHuman = formatBytes(uint64(st.Size()))
			}
			h := sha256.New()
			if _, err := io.Copy(h, f); err == nil {
				info.SHA256Short = hex.EncodeToString(h.Sum(nil))[:12]
			}
		}
	}
	if info.SizeHuman == "" {
		info.SizeHuman = "n/a"
	}

	if bi, ok := debug.ReadBuildInfo(); ok {
		if bi.GoVersion != "" {
			info.GoVersion = formatGoVersion(bi.GoVersion)
		}
		for _, s := range bi.Settings {
			switch s.Key {
			case "CGO_ENABLED":
				info.CGOEnabled = s.Value
			case "vcs.revision":
				if len(s.Value) > 12 {
					info.VCSRevision = s.Value[:12]
				} else {
					info.VCSRevision = s.Value
				}
			case "vcs.time":
				info.VCSTime = s.Value
			}
		}
	}

	return info
}

func readCgroupMemory() cgroupStats {
	curRaw, err := os.ReadFile("/sys/fs/cgroup/memory.current")
	if err != nil {
		return cgroupStats{Available: false, Summary: "n/a"}
	}
	cur, err := strconv.ParseUint(strings.TrimSpace(string(curRaw)), 10, 64)
	if err != nil {
		return cgroupStats{Available: false, Summary: "n/a"}
	}

	stats := cgroupStats{
		Available:    true,
		CurrentBytes: cur,
	}

	maxRaw, err := os.ReadFile("/sys/fs/cgroup/memory.max")
	if err == nil {
		maxStr := strings.TrimSpace(string(maxRaw))
		if maxStr != "" && maxStr != "max" {
			if maxVal, err := strconv.ParseUint(maxStr, 10, 64); err == nil && maxVal > 0 {
				stats.MaxBytes = maxVal
				stats.UsagePct = (float64(cur) / float64(maxVal)) * 100
				stats.Summary = fmt.Sprintf("%s / %s (%.1f%%)", formatBytes(cur), formatBytes(maxVal), stats.UsagePct)
				return stats
			}
		}
	}

	stats.Summary = fmt.Sprintf("%s / unbounded", formatBytes(cur))
	return stats
}

func parseRequestTrace(r *http.Request) requestTrace {
	host := r.Host
	if host == "" {
		host = "localhost"
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if proto == "" {
		if r.TLS != nil {
			proto = "https"
		} else {
			proto = "http"
		}
	}
	country := r.Header.Get("CF-IPCountry")
	if country == "" {
		country = "local"
	}
	ray := r.Header.Get("CF-Ray")
	pop := "direct"
	if ray != "" {
		if idx := strings.LastIndex(ray, "-"); idx != -1 && idx+1 < len(ray) {
			pop = ray[idx+1:]
		}
	} else {
		ray = "none"
	}

	return requestTrace{
		Host:    host,
		Proto:   proto,
		Country: country,
		CFRay:   ray,
		Pop:     pop,
	}
}

func collectMeta(r *http.Request, countReq bool, themes *themeStore) metaPayload {
	var reqs uint64
	if countReq {
		reqs = reqCounter.Add(1)
	} else {
		reqs = reqCounter.Load()
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	uptime := time.Since(startedAt)

	return metaPayload{
		Trace: parseRequestTrace(r),
		Pod: podIdentity{
			Name:      envOr("POD_NAME", "local"),
			Namespace: envOr("POD_NAMESPACE", "apps"),
			IP:        envOr("POD_IP", "127.0.0.1"),
			Node:      envOr("NODE_NAME", "e2-micro"),
		},
		Runtime: runtimeStats{
			Uptime:         uptime.Truncate(time.Second).String(),
			UptimeSeconds:  int64(uptime.Seconds()),
			RequestsTotal:  reqs,
			Goroutines:     runtime.NumGoroutine(),
			GCCycles:       ms.NumGC,
			HeapAllocBytes: ms.Alloc,
			HeapSysBytes:   ms.HeapSys,
			HeapAllocHuman: formatBytes(ms.Alloc),
			HeapSysHuman:   formatBytes(ms.HeapSys),
			CgroupMemory:   readCgroupMemory(),
		},
		Binary: selfInfo,
		Theme:  themes.get(),
	}
}

func buildHandler(themes *themeStore, verifier *cfAccessVerifier) http.Handler {
	mux := http.NewServeMux()

	authorizeAdmin := func(w http.ResponseWriter, r *http.Request) (string, bool, bool) {
		if !isAdminHost(r) {
			http.Error(w, "forbidden: admin host required", http.StatusForbidden)
			return "", false, false
		}
		if verifier == nil {
			return accessActor(r), false, true
		}
		email, err := verifier.verifyRequest(r)
		if err != nil {
			log.Printf("admin jwt verification failed (%s %s): %v", r.Method, r.URL.Path, err)
			http.Error(w, "unauthorized: valid cloudflare access jwt required", http.StatusUnauthorized)
			return "", false, false
		}
		return email, true, true
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if isAdminHost(r) {
			user, verified, ok := authorizeAdmin(w, r)
			if !ok {
				return
			}
			meta := collectMeta(r, false, themes)
			data := adminPageData{
				Pod:         meta.Pod,
				Trace:       meta.Trace,
				User:        user,
				JWTVerified: verified,
				Saved:       r.URL.Query().Get("saved") == "1",
				Reset:       r.URL.Query().Get("reset") == "1",
				Resolved:    themes.resolve(),
				Palettes:    palettes,
				Fonts:       fonts,
				Accents:     accents,
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			if err := adminTmpl.Execute(w, data); err != nil {
				log.Printf("admin template render error: %v", err)
			}
			return
		}

		meta := collectMeta(r, true, themes)
		data := hubPageData{
			metaPayload: meta,
			Resolved:    themes.resolve(),
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := pageTmpl.Execute(w, data); err != nil {
			log.Printf("template render error: %v", err)
		}
	})

	mux.HandleFunc("/theme", func(w http.ResponseWriter, r *http.Request) {
		actor, _, ok := authorizeAdmin(w, r)
		if !ok {
			return
		}

		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"theme":    themes.get(),
				"palettes": palettes,
				"fonts":    fonts,
				"accents":  accents,
			})
		case http.MethodPost:
			var paletteID, fontID, accentID string
			if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				var req struct {
					Palette string `json:"palette"`
					Font    string `json:"font"`
					Accent  string `json:"accent"`
				}
				if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
					http.Error(w, "invalid json body", http.StatusBadRequest)
					return
				}
				paletteID, fontID, accentID = req.Palette, req.Font, req.Accent
			} else {
				if err := r.ParseForm(); err != nil {
					http.Error(w, "invalid form body", http.StatusBadRequest)
					return
				}
				paletteID = r.FormValue("palette")
				fontID = r.FormValue("font")
				accentID = r.FormValue("accent")
			}

			cur := themes.get()
			if paletteID == "" {
				paletteID = cur.Palette
			}
			if fontID == "" {
				fontID = cur.Font
			}
			if accentID == "" {
				accentID = cur.Accent
			}

			updated, err := themes.update(paletteID, fontID, accentID, actor)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			log.Printf("theme updated by %s: palette=%s font=%s accent=%s", updated.UpdatedBy, updated.Palette, updated.Font, updated.Accent)

			if wantsJSON(r) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				_ = json.NewEncoder(w).Encode(updated)
				return
			}
			http.Redirect(w, r, "/?saved=1", http.StatusSeeOther)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/theme/reset", func(w http.ResponseWriter, r *http.Request) {
		actor, _, ok := authorizeAdmin(w, r)
		if !ok {
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		updated := themes.reset(actor)
		log.Printf("theme reset to defaults by %s", updated.UpdatedBy)

		if wantsJSON(r) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_ = json.NewEncoder(w).Encode(updated)
			return
		}
		http.Redirect(w, r, "/?reset=1", http.StatusSeeOther)
	})

	mux.HandleFunc("/meta", func(w http.ResponseWriter, r *http.Request) {
		data := collectMeta(r, false, themes)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(data); err != nil {
			log.Printf("meta encode error: %v", err)
		}
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		cg := readCgroupMemory()

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		fmt.Fprintf(w, "# HELP edge_hub_requests_total total http requests served\n")
		fmt.Fprintf(w, "# TYPE edge_hub_requests_total counter\n")
		fmt.Fprintf(w, "edge_hub_requests_total %d\n", reqCounter.Load())
		fmt.Fprintf(w, "# HELP edge_hub_uptime_seconds process uptime in seconds\n")
		fmt.Fprintf(w, "# TYPE edge_hub_uptime_seconds gauge\n")
		fmt.Fprintf(w, "edge_hub_uptime_seconds %.0f\n", time.Since(startedAt).Seconds())
		fmt.Fprintf(w, "# HELP edge_hub_mem_alloc_bytes heap memory currently allocated\n")
		fmt.Fprintf(w, "# TYPE edge_hub_mem_alloc_bytes gauge\n")
		fmt.Fprintf(w, "edge_hub_mem_alloc_bytes %d\n", ms.Alloc)
		fmt.Fprintf(w, "# HELP edge_hub_goroutines current number of goroutines\n")
		fmt.Fprintf(w, "# TYPE edge_hub_goroutines gauge\n")
		fmt.Fprintf(w, "edge_hub_goroutines %d\n", runtime.NumGoroutine())
		if cg.Available {
			fmt.Fprintf(w, "# HELP edge_hub_cgroup_memory_bytes current cgroup memory usage\n")
			fmt.Fprintf(w, "# TYPE edge_hub_cgroup_memory_bytes gauge\n")
			fmt.Fprintf(w, "edge_hub_cgroup_memory_bytes %d\n", cg.CurrentBytes)
		}
	})

	return mux
}

func main() {
	selfInfo = inspectSelf()
	themes := newThemeStore()
	verifier := newCFAccessVerifier(os.Getenv("CF_ACCESS_TEAM_DOMAIN"), os.Getenv("CF_ACCESS_AUD"))
	addr := envOr("LISTEN_ADDR", ":8080")

	srv := &http.Server{
		Addr:              addr,
		Handler:           buildHandler(themes, verifier),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("hub listening on %s (bin=%s size=%s sha256=%s jwt_verify=%t)", addr, selfInfo.Path, selfInfo.SizeHuman, selfInfo.SHA256Short, verifier != nil)
	log.Fatal(srv.ListenAndServe())
}

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>edge-k3s | jordan lenchitz</title>
  <style>
    :root {
      color-scheme: {{.Resolved.ColorScheme}};
      --bg: {{.Resolved.Bg}};
      --fg: {{.Resolved.Fg}};
      --heading: {{.Resolved.Heading}};
      --muted: {{.Resolved.Muted}};
      --subtle: {{.Resolved.Subtle}};
      --body-list: {{.Resolved.BodyList}};
      --link: {{.Resolved.Link}};
      --border: {{.Resolved.Border}};
      --divider: {{.Resolved.Divider}};
      --trace: {{.Resolved.Trace}};
      --font: {{.Resolved.FontStack}};
    }
    body {
      margin: 0;
      padding: 2.75rem 1.25rem 3.5rem;
      font-family: var(--font);
      background: var(--bg);
      color: var(--fg);
      line-height: 1.65;
      font-size: 1.08rem;
    }
    main { max-width: 660px; margin: 0 auto; }
    h1 { font-size: 1.65rem; font-weight: 500; color: var(--heading); margin: 0 0 0.4rem; }
    h2 {
      font-size: 1.15rem;
      font-weight: 500;
      color: var(--muted);
      margin: 1.8rem 0 0.55rem;
    }
    p { margin: 0 0 1.25rem; color: var(--muted); }
    ul { list-style: none; padding: 0; margin: 0 0 1.5rem; }
    li { margin: 0.4rem 0; }
    a { color: var(--link); text-decoration: none; }
    a:hover { text-decoration: underline; }
    .desc { color: var(--subtle); }
    .panel {
      border-left: 2px solid var(--border);
      padding: 0.25rem 0 0.25rem 1rem;
      margin-bottom: 1.1rem;
      overflow-x: auto;
    }
    .trace {
      margin: 0;
      font-family: inherit;
      color: var(--trace);
      font-size: 1rem;
      white-space: pre-wrap;
      word-break: break-word;
    }
    .sub {
      margin-top: 0.45rem;
      font-size: 0.94rem;
      color: var(--subtle);
    }
    .sub span { color: var(--fg); }
    .kv {
      display: grid;
      grid-template-columns: minmax(115px, 150px) 1fr;
      gap: 0.28rem 0.75rem;
      font-size: 0.98rem;
    }
    .k { color: var(--subtle); }
    .v { color: var(--fg); word-break: break-word; }
    .bullets {
      list-style: disc;
      padding-left: 1.25rem;
      margin: 0;
      color: var(--body-list);
      font-size: 1rem;
    }
    .bullets li { margin: 0.3rem 0; }
    .bullets ul {
      list-style: circle;
      padding-left: 1.25rem;
      margin: 0.2rem 0 0.35rem;
      color: var(--muted);
    }
    .footer {
      margin-top: 1.75rem;
      padding-top: 0.9rem;
      border-top: 1px solid var(--divider);
      font-size: 0.92rem;
      color: var(--subtle);
      display: flex;
      justify-content: space-between;
      flex-wrap: wrap;
      gap: 0.5rem;
    }
  </style>
</head>
<body>
  <main>
    <h1>edge-k3s</h1>
    <p>served from a single gcp always-free e2-micro vm (1 gb ram) running k3s, flux gitops, and a zero-port cloudflare tunnel.</p>

    <h2>live request trace</h2>
    <div class="panel">
      <pre class="trace">you ({{.Trace.Country}}) -&gt; cloudflare edge ({{.Trace.Pop}}) -&gt; outbound tunnel -&gt; cloudflared (networking) -&gt; ClusterIP hub:8080 ({{.Pod.Namespace}}) -&gt; {{.Pod.Name}}</pre>
      <div class="sub">
        host <span>{{.Trace.Host}}</span> · proto <span>{{.Trace.Proto}}</span> · cf-ray <span>{{.Trace.CFRay}}</span>
      </div>
    </div>

    <h2>how this page reached you (0 inbound ports)</h2>
    <div class="panel">
      <ul class="bullets">
        <li>0 public inbound ports are open on this vm
          <ul>
            <li>vpc firewall is deny-all ingress</li>
            <li>ssh is iap-tunnel only</li>
          </ul>
        </li>
        <li>cloudflared in the networking namespace dials outbound-only connections to cloudflare edge</li>
        <li>default-deny network policies and restricted pod security standards isolate this pod inside {{.Pod.Namespace}}
          <ul>
            <li>non-root uid 65532</li>
            <li>read-only rootfs</li>
            <li>all capabilities dropped</li>
            <li>RuntimeDefault seccomp</li>
          </ul>
        </li>
      </ul>
    </div>

    <h2>self-inspection</h2>
    <div class="panel">
      <div class="kv">
        <div class="k">pod</div><div class="v">{{.Pod.Name}} ({{.Pod.Namespace}} · {{.Pod.IP}})</div>
        <div class="k">node</div><div class="v">{{.Pod.Node}}</div>
        <div class="k">cgroup memory</div><div class="v">{{.Runtime.CgroupMemory.Summary}}</div>
        <div class="k">go heap</div><div class="v">{{.Runtime.HeapAllocHuman}} alloc / {{.Runtime.HeapSysHuman}} sys · {{.Runtime.Goroutines}} goroutines · {{.Runtime.GCCycles}} gc</div>
        <div class="k">uptime / reqs</div><div class="v">{{.Runtime.Uptime}} · {{.Runtime.RequestsTotal}} served</div>
        <div class="k">runtime</div><div class="v">{{.Binary.GoVersion}} ({{.Binary.GOOS}}/{{.Binary.GOARCH}} · cgo={{.Binary.CGOEnabled}})</div>
        <div class="k">binary</div><div class="v">{{.Binary.Path}} · {{.Binary.SizeHuman}} ({{.Binary.SizeBytes}} B) · sha256 {{.Binary.SHA256Short}}</div>
      </div>
    </div>

    <h2>links</h2>
    <ul>
      <li><a href="https://status.jordan-lenchitz.org">status.jordan-lenchitz.org</a> <span class="desc">(gatus uptime)</span></li>
      <li><a href="https://resume.jordanlenchitz.org">resume.jordanlenchitz.org</a> <span class="desc">(resume)</span></li>
      <li><a href="https://jordanlenchitz.fyi">jordanlenchitz.fyi</a> <span class="desc">(2d collatz tree)</span></li>
      <li><a href="https://jordanlenchitz.fyi/3D">jordanlenchitz.fyi/3D</a> <span class="desc">(3d collatz tree)</span></li>
      <li><a href="https://jordanlenchitz.xyz">jordanlenchitz.xyz</a> <span class="desc">(fun / chaos)</span></li>
    </ul>

    <div class="footer">
      <span>zero-dependency go static binary on distroless/static</span>
      <span><a href="/meta">/meta</a> · <a href="/healthz">/healthz</a></span>
    </div>
  </main>
</body>
</html>`

const adminHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>admin | edge-k3s</title>
  <style>
    :root {
      color-scheme: {{.Resolved.ColorScheme}};
      --bg: {{.Resolved.Bg}};
      --fg: {{.Resolved.Fg}};
      --heading: {{.Resolved.Heading}};
      --muted: {{.Resolved.Muted}};
      --subtle: {{.Resolved.Subtle}};
      --link: {{.Resolved.Link}};
      --border: {{.Resolved.Border}};
      --divider: {{.Resolved.Divider}};
      --font: {{.Resolved.FontStack}};
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 2.5rem 1.25rem 3.5rem;
      font-family: var(--font);
      background: var(--bg);
      color: var(--fg);
      line-height: 1.6;
      font-size: 1.05rem;
    }
    main { max-width: 680px; margin: 0 auto; }
    header { display: flex; justify-content: space-between; align-items: baseline; flex-wrap: wrap; gap: 0.5rem; margin-bottom: 0.4rem; }
    h1 { font-size: 1.6rem; font-weight: 500; color: var(--heading); margin: 0; }
    h2 { font-size: 1.08rem; font-weight: 500; color: var(--muted); margin: 1.5rem 0 0.65rem; }
    p { margin: 0 0 1.1rem; color: var(--muted); }
    a { color: var(--link); text-decoration: none; }
    a:hover { text-decoration: underline; }
    .header-meta {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.65rem;
      font-size: 0.88rem;
    }
    .badge {
      font-size: 0.85rem;
      color: var(--subtle);
      border: 1px solid var(--border);
      border-radius: 999px;
      padding: 0.15rem 0.65rem;
    }
    .notice {
      border-left: 3px solid var(--link);
      padding: 0.45rem 0.9rem;
      margin: 0.9rem 0 1.2rem;
      color: var(--heading);
      font-size: 0.96rem;
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
      gap: 0.65rem;
    }
    .opt {
      display: flex;
      align-items: center;
      gap: 0.55rem;
      padding: 0.6rem 0.75rem;
      border: 1px solid var(--border);
      border-radius: 6px;
      cursor: pointer;
      transition: border-color 0.15s ease;
    }
    .opt:has(input:checked) {
      border-color: var(--link);
      box-shadow: inset 0 0 0 1px var(--link);
    }
    .opt input { margin: 0; accent-color: var(--link); }
    .swatch {
      width: 18px;
      height: 18px;
      border-radius: 4px;
      border: 1px solid rgba(128,128,128,0.45);
      flex-shrink: 0;
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin-top: 1.5rem;
      align-items: center;
    }
    button {
      font-family: inherit;
      font-size: 0.98rem;
      padding: 0.5rem 1.1rem;
      border-radius: 6px;
      border: 1px solid var(--link);
      background: var(--link);
      color: var(--bg);
      cursor: pointer;
      font-weight: 600;
    }
    button.secondary {
      background: transparent;
      color: var(--fg);
      border-color: var(--border);
      font-weight: 500;
    }
    button:hover { opacity: 0.9; }
    .preview {
      margin-top: 1.4rem;
      padding: 1rem 1.15rem;
      border: 1px solid var(--border);
      border-left: 3px solid var(--link);
      border-radius: 6px;
      background: var(--bg);
      color: var(--fg);
      font-family: var(--font);
    }
    .preview h3 { margin: 0 0 0.25rem; font-weight: 500; color: var(--heading); font-size: 1.2rem; }
    .preview p { margin: 0 0 0.45rem; font-size: 0.96rem; color: var(--muted); }
    .footer {
      margin-top: 2rem;
      padding-top: 0.9rem;
      border-top: 1px solid var(--divider);
      font-size: 0.9rem;
      color: var(--subtle);
      display: flex;
      justify-content: space-between;
      flex-wrap: wrap;
      gap: 0.5rem;
    }
  </style>
</head>
<body>
  <main>
    <header>
      <h1>edge-k3s admin</h1>
      <div class="header-meta">
        <span class="badge">{{.User}}{{if .JWTVerified}} · jwt verified{{end}}</span>
        <a href="/.well-known/cloudflare-access-protected-resource/" target="_blank" rel="noopener">.well-known</a>
        <a href="/cdn-cgi/access/logout">log out</a>
      </div>
    </header>
    <p>live theme controls for <a href="https://edge.jordan-lenchitz.org" target="_blank" rel="noopener">edge.jordan-lenchitz.org</a> and <a href="https://k3s.jordan-lenchitz.org" target="_blank" rel="noopener">k3s.jordan-lenchitz.org</a>. changes apply immediately in memory on pod {{.Pod.Name}}.</p>

    {{if .Saved}}<div class="notice">Theme saved and live on the hub.</div>{{end}}
    {{if .Reset}}<div class="notice">Theme reset to default (GitHub Dark + Garamond).</div>{{end}}

    <form method="post" action="/theme" id="theme-form">
      <h2>color palette</h2>
      <div class="grid">
        {{range .Palettes}}
        <label class="opt">
          <input type="radio" name="palette" value="{{.ID}}" data-bg="{{.Bg}}" data-fg="{{.Fg}}" data-heading="{{.Heading}}" data-muted="{{.Muted}}" data-link="{{.Link}}" data-border="{{.Border}}" {{if eq $.Resolved.State.Palette .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>

      <h2>font family</h2>
      <div class="grid">
        {{range .Fonts}}
        <label class="opt" style="{{.FontCSS}}">
          <input type="radio" name="font" value="{{.ID}}" data-stack="{{.Stack}}" {{if eq $.Resolved.State.Font .ID}}checked{{end}}>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>

      <h2>link / accent color</h2>
      <div class="grid">
        {{range .Accents}}
        <label class="opt">
          <input type="radio" name="accent" value="{{.ID}}" data-color="{{.Color}}" {{if eq $.Resolved.State.Accent .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>

      <div class="preview" id="preview">
        <h3>edge-k3s live preview</h3>
        <p>served from a single gcp always-free e2-micro vm running k3s, flux gitops, and a zero-port cloudflare tunnel.</p>
        <a href="https://edge.jordan-lenchitz.org" target="_blank" rel="noopener">open live hub &rarr;</a>
      </div>

      <div class="actions">
        <button type="submit">Apply to Live Hub</button>
      </div>
    </form>

    <form method="post" action="/theme/reset" style="margin-top:0.65rem;">
      <button type="submit" class="secondary">Reset to Default</button>
    </form>

    <div class="footer">
      <span>{{if .Resolved.State.UpdatedAt}}last updated {{.Resolved.State.UpdatedAt}} by {{.Resolved.State.UpdatedBy}}{{else}}using default theme{{end}}</span>
      <span><a href="/theme">/theme</a> · <a href="/meta">/meta</a> · <a href="/healthz">/healthz</a></span>
    </div>
  </main>
  <script>
    (function() {
      var form = document.getElementById('theme-form');
      var preview = document.getElementById('preview');
      function updatePreview() {
        var p = form.querySelector('input[name="palette"]:checked');
        var f = form.querySelector('input[name="font"]:checked');
        var a = form.querySelector('input[name="accent"]:checked');
        if (!p || !f || !a) return;
        var link = a.dataset.color || p.dataset.link;
        preview.style.background = p.dataset.bg;
        preview.style.color = p.dataset.fg;
        preview.style.borderColor = p.dataset.border;
        preview.style.borderLeftColor = link;
        preview.style.fontFamily = f.dataset.stack;
        preview.querySelector('h3').style.color = p.dataset.heading;
        preview.querySelector('p').style.color = p.dataset.muted;
        preview.querySelector('a').style.color = link;
      }
      form.addEventListener('change', updatePreview);
      updatePreview();
    })();
  </script>
</body>
</html>`
