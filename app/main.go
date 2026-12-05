package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"runtime"
	"sync/atomic"
	"time"
)

var (
	startedAt   = time.Now()
	reqCounter  atomic.Uint64
	pageTmpl    = template.Must(template.New("index").Parse(indexHTML))
)

type pageData struct {
	Pod     string
	Node    string
	Uptime  string
	MemKB   uint64
	Reqs    uint64
	GoArch  string
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := envOr("LISTEN_ADDR", ":8080")
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		reqs := reqCounter.Add(1)
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)

		data := pageData{
			Pod:    envOr("POD_NAME", "local"),
			Node:   envOr("NODE_NAME", "e2-micro"),
			Uptime: time.Since(startedAt).Truncate(time.Second).String(),
			MemKB:  ms.Alloc / 1024,
			Reqs:   reqs,
			GoArch: runtime.GOARCH,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := pageTmpl.Execute(w, data); err != nil {
			log.Printf("template render error: %v", err)
		}
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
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
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("hub listening on %s", addr)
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
      padding: 3rem 1.5rem;
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      background: #0d1117;
      color: #c9d1d9;
      line-height: 1.65;
    }
    main { max-width: 640px; margin: 0 auto; }
    h1 { font-size: 1.25rem; font-weight: 600; color: #f0f6fc; margin: 0 0 0.5rem; }
    p { margin: 0 0 1.5rem; color: #8b949e; }
    ul { list-style: none; padding: 0; margin: 0 0 2rem; }
    li { margin: 0.55rem 0; }
    a { color: #58a6ff; text-decoration: none; }
    a:hover { text-decoration: underline; }
    .desc { color: #8b949e; }
    .meta {
      border-top: 1px solid #21262d;
      padding-top: 1rem;
      font-size: 0.85rem;
      color: #8b949e;
    }
    .meta span { color: #c9d1d9; }
  </style>
</head>
<body>
  <main>
    <h1>edge-k3s</h1>
    <p>served from a single gcp always-free e2-micro (1 gb ram) running k3s, flux gitops, and a zero-port cloudflare tunnel.</p>

    <ul>
      <li><a href="https://resume.jordanlenchitz.org">resume.jordanlenchitz.org</a> <span class="desc">(resume)</span></li>
      <li><a href="https://status.jordan-lenchitz.org">status.jordan-lenchitz.org</a> <span class="desc">(gatus uptime)</span></li>
      <li><a href="https://jordanlenchitz.fyi">jordanlenchitz.fyi</a> <span class="desc">(2d collatz tree)</span></li>
      <li><a href="https://jordanlenchitz.fyi/3D">jordanlenchitz.fyi/3D</a> <span class="desc">(3d collatz tree)</span></li>
      <li><a href="https://jordanlenchitz.xyz">jordanlenchitz.xyz</a> <span class="desc">(fun / chaos)</span></li>
      <li><a href="https://github.com/jordan-lenchitz/edge-k3s">github.com/jordan-lenchitz/edge-k3s</a> <span class="desc">(cluster repo)</span></li>
    </ul>

    <div class="meta">
      pod <span>{{.Pod}}</span> · node <span>{{.Node}}</span> ({{.GoArch}}) · uptime <span>{{.Uptime}}</span> · heap <span>{{.MemKB}} kb</span> · reqs <span>{{.Reqs}}</span>
    </div>
  </main>
</body>
</html>`
