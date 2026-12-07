package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var (
	startedAt  = time.Now()
	reqCounter atomic.Uint64
	pageTmpl   = template.Must(template.New("index").Parse(indexHTML))
	selfInfo   binaryInfo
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
	Trace   requestTrace `json:"trace"`
	Pod     podIdentity  `json:"pod"`
	Runtime runtimeStats `json:"runtime"`
	Binary  binaryInfo   `json:"binary"`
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

func collectMeta(r *http.Request, countReq bool) metaPayload {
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
	}
}

func main() {
	selfInfo = inspectSelf()
	addr := envOr("LISTEN_ADDR", ":8080")
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data := collectMeta(r, true)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := pageTmpl.Execute(w, data); err != nil {
			log.Printf("template render error: %v", err)
		}
	})

	mux.HandleFunc("/meta", func(w http.ResponseWriter, r *http.Request) {
		data := collectMeta(r, false)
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

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("hub listening on %s (bin=%s size=%s sha256=%s)", addr, selfInfo.Path, selfInfo.SizeHuman, selfInfo.SHA256Short)
	log.Fatal(srv.ListenAndServe())
}

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>edge-k3s | jordan lenchitz</title>
  <style>
    :root { color-scheme: dark; }
    body {
      margin: 0;
      padding: 2.75rem 1.25rem 3.5rem;
      font-family: "EB Garamond", Garamond, "Adobe Garamond Pro", Georgia, "Times New Roman", serif;
      background: #0d1117;
      color: #d0d7de;
      line-height: 1.65;
      font-size: 1.08rem;
    }
    main { max-width: 660px; margin: 0 auto; }
    h1 { font-size: 1.65rem; font-weight: 500; color: #f0f6fc; margin: 0 0 0.4rem; }
    h2 {
      font-size: 1.15rem;
      font-weight: 500;
      color: #9aa4b0;
      margin: 1.8rem 0 0.55rem;
    }
    p { margin: 0 0 1.25rem; color: #9aa4b0; }
    ul { list-style: none; padding: 0; margin: 0 0 1.5rem; }
    li { margin: 0.4rem 0; }
    a { color: #79c0ff; text-decoration: none; }
    a:hover { text-decoration: underline; }
    .desc { color: #8b949e; }
    .panel {
      border-left: 2px solid #262c36;
      padding: 0.25rem 0 0.25rem 1rem;
      margin-bottom: 1.1rem;
      overflow-x: auto;
    }
    .trace {
      margin: 0;
      font-family: inherit;
      color: #e6edf3;
      font-size: 1rem;
      white-space: pre-wrap;
      word-break: break-word;
    }
    .sub {
      margin-top: 0.45rem;
      font-size: 0.94rem;
      color: #8b949e;
    }
    .sub span { color: #d0d7de; }
    .kv {
      display: grid;
      grid-template-columns: minmax(115px, 150px) 1fr;
      gap: 0.28rem 0.75rem;
      font-size: 0.98rem;
    }
    .k { color: #8b949e; }
    .v { color: #d0d7de; word-break: break-word; }
    .bullets {
      list-style: disc;
      padding-left: 1.25rem;
      margin: 0;
      color: #b1bac4;
      font-size: 1rem;
    }
    .bullets li { margin: 0.3rem 0; }
    .bullets ul {
      list-style: circle;
      padding-left: 1.25rem;
      margin: 0.2rem 0 0.35rem;
      color: #9aa4b0;
    }
    .footer {
      margin-top: 1.75rem;
      padding-top: 0.9rem;
      border-top: 1px solid #21262d;
      font-size: 0.92rem;
      color: #8b949e;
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
      <li><a href="https://resume.jordanlenchitz.org">resume.jordanlenchitz.org</a> <span class="desc">(resume)</span></li>
      <li><a href="https://status.jordan-lenchitz.org">status.jordan-lenchitz.org</a> <span class="desc">(gatus uptime)</span></li>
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
