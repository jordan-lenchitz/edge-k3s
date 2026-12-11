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
	tmplFuncs  = template.FuncMap{
		"formatCommas": formatIntWithCommas,
	}
	pageTmpl  = template.Must(template.New("index").Funcs(tmplFuncs).Parse(indexHTML))
	adminTmpl = template.Must(template.New("admin").Funcs(tmplFuncs).Parse(adminHTML))
	selfInfo  binaryInfo
)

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
	Trace   requestTrace   `json:"trace"`
	Pod     podIdentity    `json:"pod"`
	Runtime runtimeStats   `json:"runtime"`
	Binary  binaryInfo     `json:"binary"`
	Theme   themeState     `json:"theme"`
	Factor  factorSnapshot `json:"factor"`
}

type hubPageData struct {
	metaPayload
	Resolved resolvedTheme
}

type adminPageData struct {
	Pod                 podIdentity
	Trace               requestTrace
	User                string
	JWTVerified         bool
	Saved               bool
	Reset               bool
	Resolved            resolvedTheme
	Factor              factorSnapshot
	AdminGoogleFontsURL template.URL
	DarkPalettes         []themePalette
	DarkRoygbivPalettes  []themePalette
	LightPalettes        []themePalette
	LightRoygbivPalettes []themePalette
	HighContrastPalettes []themePalette
	Fonts                []themeFont
	Accents             []themeAccent
	Widths              []themeOption
	Scales              []themeOption
	PanelStyles         []themeOption
	Textures            []themeOption
	HeadingStyles       []themeOption
	LinkStyles          []themeOption
	Difficulties        []themeOption
	Placements          []themeOption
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

func collectMeta(r *http.Request, countReq bool, themes *themeStore, factor *factorWorker) metaPayload {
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
		Factor: factor.snapshot(),
	}
}

func buildHandler(themes *themeStore, factor *factorWorker, verifier *cfAccessVerifier) http.Handler {
	if factor == nil {
		factor = newFactorWorker()
	}
	mux := http.NewServeMux()
	adminFontsURL := allAdminGoogleFontsURL()
	darkPalettes := palettesByGroup("dark")
	darkRoygbivPalettes := palettesByGroup("dark-roygbiv")
	lightPalettes := palettesByGroup("light")
	lightRoygbivPalettes := palettesByGroup("light-roygbiv")
	highContrastPalettes := palettesByGroup("high-contrast")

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
			meta := collectMeta(r, false, themes, factor)
			data := adminPageData{
				Pod:                 meta.Pod,
				Trace:               meta.Trace,
				User:                user,
				JWTVerified:         verified,
				Saved:               r.URL.Query().Get("saved") == "1",
				Reset:               r.URL.Query().Get("reset") == "1",
				Resolved:            themes.resolve(),
				Factor:              meta.Factor,
				AdminGoogleFontsURL: adminFontsURL,
				DarkPalettes:         darkPalettes,
				DarkRoygbivPalettes:  darkRoygbivPalettes,
				LightPalettes:        lightPalettes,
				LightRoygbivPalettes: lightRoygbivPalettes,
				HighContrastPalettes: highContrastPalettes,
				Fonts:                fonts,
				Accents:             accents,
				Widths:              widthOptions,
				Scales:              scaleOptions,
				PanelStyles:         panelStyleOptions,
				Textures:            textureOptions,
				HeadingStyles:       headingStyleOptions,
				LinkStyles:          linkStyleOptions,
				Difficulties:        difficultyOptions,
				Placements:          placementOptions,
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			if err := adminTmpl.Execute(w, data); err != nil {
				log.Printf("admin template render error: %v", err)
			}
			return
		}

		meta := collectMeta(r, true, themes, factor)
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
				"theme":          themes.get(),
				"factor":         factor.snapshot(),
				"palettes":       palettes,
				"fonts":          fonts,
				"accents":        accents,
				"widths":         widthOptions,
				"scales":         scaleOptions,
				"panel_styles":   panelStyleOptions,
				"textures":       textureOptions,
				"heading_styles": headingStyleOptions,
				"link_styles":    linkStyleOptions,
				"difficulties":   difficultyOptions,
				"placements":     placementOptions,
			})
		case http.MethodPost:
			var patch themePatch
			if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&patch); err != nil {
					http.Error(w, "invalid json body", http.StatusBadRequest)
					return
				}
			} else {
				if err := r.ParseForm(); err != nil {
					http.Error(w, "invalid form body", http.StatusBadRequest)
					return
				}
				patch = themePatchFromForm(r.Form)
			}

			updated, err := themes.apply(patch, actor)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			factor.configure(updated.FactorizerEnabled, updated.FactorizerDifficulty)
			log.Printf("theme updated by %s: palette=%s font=%s accent=%s factorizer=%t(%s)",
				updated.UpdatedBy, updated.Palette, updated.Font, updated.Accent,
				updated.FactorizerEnabled, updated.FactorizerDifficulty)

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
		factor.configure(false, updated.FactorizerDifficulty)
		log.Printf("theme reset to defaults by %s", updated.UpdatedBy)

		if wantsJSON(r) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_ = json.NewEncoder(w).Encode(updated)
			return
		}
		http.Redirect(w, r, "/?reset=1", http.StatusSeeOther)
	})

	mux.HandleFunc("/factor", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(factor.snapshot())
	})

	mux.HandleFunc("/meta", func(w http.ResponseWriter, r *http.Request) {
		data := collectMeta(r, false, themes, factor)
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
		fs := factor.snapshot()
		fEnabled := 0
		if fs.Enabled {
			fEnabled = 1
		}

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
		fmt.Fprintf(w, "# HELP edge_hub_factorizer_enabled whether the live semiprime factorizer is active\n")
		fmt.Fprintf(w, "# TYPE edge_hub_factorizer_enabled gauge\n")
		fmt.Fprintf(w, "edge_hub_factorizer_enabled %d\n", fEnabled)
		fmt.Fprintf(w, "# HELP edge_hub_factorizer_solved_total total semiprimes factored since pod start\n")
		fmt.Fprintf(w, "# TYPE edge_hub_factorizer_solved_total counter\n")
		fmt.Fprintf(w, "edge_hub_factorizer_solved_total %d\n", fs.SolvedCount)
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
	factor := newFactorWorker()
	verifier := newCFAccessVerifier(os.Getenv("CF_ACCESS_TEAM_DOMAIN"), os.Getenv("CF_ACCESS_AUD"))
	addr := envOr("LISTEN_ADDR", ":8080")

	srv := &http.Server{
		Addr:              addr,
		Handler:           buildHandler(themes, factor, verifier),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("hub listening on %s (bin=%s size=%s sha256=%s jwt_verify=%t)", addr, selfInfo.Path, selfInfo.SizeHuman, selfInfo.SHA256Short, verifier != nil)
	log.Fatal(srv.ListenAndServe())
}
