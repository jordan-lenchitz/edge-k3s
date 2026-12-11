package main

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>edge-k3s | jordan lenchitz</title>
  {{- if .Resolved.GoogleFontsURL}}
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="{{.Resolved.GoogleFontsURL}}">
  {{- end}}
  <style>
    :root {
      color-scheme: {{.Resolved.ColorScheme}};
      --bg: {{.Resolved.Bg}};
      --surface: {{.Resolved.Surface}};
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
      --max-width: {{.Resolved.MaxWidth}};
      --font-size: {{.Resolved.FontSize}};
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      padding: 2.75rem 1.25rem 3.5rem;
      font-family: var(--font);
      background-color: var(--bg);
      color: var(--fg);
      line-height: 1.65;
      font-size: var(--font-size);
    }
    body.texture-dots {
      background-image: radial-gradient(color-mix(in srgb, var(--border) 75%, transparent) 1px, transparent 1px);
      background-size: 20px 20px;
    }
    body.texture-grid {
      background-image:
        linear-gradient(to right, color-mix(in srgb, var(--border) 42%, transparent) 1px, transparent 1px),
        linear-gradient(to bottom, color-mix(in srgb, var(--border) 42%, transparent) 1px, transparent 1px);
      background-size: 28px 28px;
    }
    body.texture-glow {
      background-image: radial-gradient(ellipse 80% 45% at 50% -10%, color-mix(in srgb, var(--link) 18%, transparent), transparent 70%);
      background-repeat: no-repeat;
    }
    body.texture-scanlines {
      background-image: repeating-linear-gradient(
        to bottom,
        transparent 0px,
        transparent 3px,
        color-mix(in srgb, var(--border) 28%, transparent) 3px,
        color-mix(in srgb, var(--border) 28%, transparent) 4px
      );
    }
    main { max-width: var(--max-width); margin: 0 auto; }
    .banner {
      display: inline-block;
      margin: 0 0 0.85rem;
      padding: 0.22rem 0.72rem;
      font-size: 0.88em;
      color: var(--link);
      background: color-mix(in srgb, var(--link) 10%, var(--bg));
      border: 1px solid color-mix(in srgb, var(--link) 35%, var(--border));
      border-radius: 999px;
    }
    h1 { font-size: 1.65em; font-weight: 500; color: var(--heading); margin: 0 0 0.4rem; }
    h2 {
      font-size: 1.12em;
      font-weight: 500;
      color: var(--muted);
      margin: 1.8rem 0 0.55rem;
    }
    body.hstyle-italic h1, body.hstyle-italic h2 { font-style: italic; }
    body.hstyle-uppercase h2 {
      text-transform: uppercase;
      letter-spacing: 0.09em;
      font-size: 0.88em;
    }
    body.hstyle-mono h1, body.hstyle-mono h2 {
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      letter-spacing: -0.02em;
    }
    p { margin: 0 0 1.25rem; color: var(--muted); }
    ul { list-style: none; padding: 0; margin: 0 0 1.5rem; }
    li { margin: 0.4rem 0; }
    a { color: var(--link); text-decoration: none; }
    a:hover { text-decoration: underline; }
    body.lstyle-always a { text-decoration: underline; text-underline-offset: 0.18em; }
    body.lstyle-dotted a {
      text-decoration: underline dotted;
      text-underline-offset: 0.22em;
    }
    body.lstyle-dotted a:hover { text-decoration: underline solid; }
    .desc { color: var(--subtle); }
    .panel {
      border-left: 2px solid var(--border);
      padding: 0.25rem 0 0.25rem 1rem;
      margin-bottom: 1.1rem;
      overflow-x: auto;
    }
    body.panel-card .panel {
      border: 1px solid var(--border);
      border-radius: 8px;
      background: var(--surface);
      padding: 0.85rem 1.05rem;
    }
    body.panel-minimal .panel {
      border: none;
      padding: 0.1rem 0;
    }
    body.panel-technical .panel {
      border: 1px dashed var(--border);
      border-radius: 4px;
      padding: 0.7rem 1rem;
    }
    .trace {
      margin: 0;
      font-family: inherit;
      color: var(--trace);
      font-size: 0.94em;
      white-space: pre-wrap;
      word-break: break-word;
    }
    .sub {
      margin-top: 0.45rem;
      font-size: 0.88em;
      color: var(--subtle);
    }
    .sub span { color: var(--fg); }
    .kv {
      display: grid;
      grid-template-columns: minmax(115px, 150px) 1fr;
      gap: 0.28rem 0.75rem;
      font-size: 0.92em;
    }
    .k { color: var(--subtle); }
    .v { color: var(--fg); word-break: break-word; }
    .bullets {
      list-style: disc;
      padding-left: 1.25rem;
      margin: 0;
      color: var(--body-list);
      font-size: 0.95em;
    }
    .bullets li { margin: 0.3rem 0; }
    .bullets ul {
      list-style: circle;
      padding-left: 1.25rem;
      margin: 0.2rem 0 0.35rem;
      color: var(--muted);
    }
    .factor-num {
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      font-variant-numeric: tabular-nums;
      font-size: 1.02em;
      color: var(--heading);
      word-break: break-all;
    }
    .factor-result {
      margin-top: 0.35rem;
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      font-variant-numeric: tabular-nums;
      font-size: 0.94em;
      color: var(--muted);
      min-height: 1.5em;
    }
    .factor-result.solved { color: var(--link); }
    .factor-meta {
      margin-top: 0.4rem;
      font-size: 0.84em;
      color: var(--subtle);
    }
    .factor-last {
      margin: 0.55rem 0 0;
      padding: 0.45rem 0 0;
      border-top: 1px solid var(--divider);
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      font-variant-numeric: tabular-nums;
      font-size: 0.8em;
      color: var(--subtle);
      word-break: break-all;
    }
    .factor-last .fh-eq { color: var(--fg); }
    @keyframes pulseDot {
      0%, 100% { opacity: 0.35; }
      50% { opacity: 1; }
    }
    .thinking-dots { animation: pulseDot 1.3s ease-in-out infinite; }
    .footer {
      margin-top: 1.75rem;
      padding-top: 0.9rem;
      border-top: 1px solid var(--divider);
      font-size: 0.86em;
      color: var(--subtle);
      display: flex;
      justify-content: space-between;
      flex-wrap: wrap;
      gap: 0.5rem;
    }
  </style>
</head>
<body class="panel-{{.Resolved.State.PanelStyle}} texture-{{.Resolved.State.Texture}} hstyle-{{.Resolved.State.HeadingStyle}} lstyle-{{.Resolved.State.LinkStyle}}">
  {{- define "factorizer"}}
  {{- if .Resolved.State.FactorizerEnabled}}
  <section id="factor-section">
    <h2>live semiprime factorization</h2>
    <div class="panel">
      <div class="factor-num" id="factor-n">{{if .Factor.N}}{{.Factor.N}}{{else}}generating semiprime...{{end}}</div>
      <div class="factor-result{{if eq .Factor.Status "solved"}} solved{{end}}" id="factor-result">
        {{- if eq .Factor.Status "solved"}}
          = {{.Factor.P}} &times; {{.Factor.Q}}
        {{- else}}
          <span class="thinking-dots">thinking...</span>
        {{- end}}
      </div>
      <div class="factor-meta" id="factor-meta">
        {{- if .Factor.Bits}}{{.Factor.Bits}}-bit semiprime · {{end}}difficulty {{.Resolved.State.FactorizerDifficulty}} · pollard-brent on {{.Pod.Name}}
      </div>
      <div class="factor-last" id="factor-last" {{if or (not .Factor.History) (eq .Factor.Status "solved")}}style="display:none"{{end}}>
        {{- if and .Factor.History (ne .Factor.Status "solved")}}
        {{- with index .Factor.History 0}}
        last solved: <span class="fh-eq">{{.N}}</span> = {{.P}} &times; {{.Q}} ({{.DurationMs}}ms)
        {{- end}}
        {{- end}}
      </div>
    </div>
  </section>
  {{- end}}
  {{- end}}
  <main>
    {{- if .Resolved.State.StatusBanner}}
    <div class="banner">{{.Resolved.State.StatusBanner}}</div>
    {{- end}}
    <h1>edge-k3s</h1>
    <p>{{.Resolved.Tagline}}</p>

    {{- if eq .Resolved.State.FactorizerPlacement "top"}}
      {{- template "factorizer" .}}
    {{- end}}

    {{- if not .Resolved.State.HideTrace}}
    <h2>live request trace</h2>
    <div class="panel">
      <pre class="trace">you ({{.Trace.Country}}) -&gt; cloudflare edge ({{.Trace.Pop}}) -&gt; outbound tunnel -&gt; cloudflared (networking) -&gt; ClusterIP hub:8080 ({{.Pod.Namespace}}) -&gt; {{.Pod.Name}}</pre>
      <div class="sub">
        host <span>{{.Trace.Host}}</span> · proto <span>{{.Trace.Proto}}</span> · cf-ray <span>{{.Trace.CFRay}}</span>
      </div>
    </div>
    {{- end}}

    {{- if not .Resolved.State.HideHow}}
    <h2>how this page reached you</h2>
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
    {{- end}}

    {{- if eq .Resolved.State.FactorizerPlacement "middle"}}
      {{- template "factorizer" .}}
    {{- end}}

    {{- if not .Resolved.State.HideSelf}}
    <h2>self-inspection</h2>
    <div class="panel">
      <div class="kv">
        <div class="k">pod</div><div class="v">{{.Pod.Name}} ({{.Pod.Namespace}} · private IP {{.Pod.IP}})</div>
        <div class="k">node</div><div class="v">{{.Pod.Node}}</div>
        <div class="k">gce silicon</div><div class="v">e2-micro · us-east1-b · Intel Broadwell (x86_64 · debian-12-bookworm · 30 GB SCSI)</div>
        <div class="k">gce posture</div><div class="v">shielded (Secure Boot · vTPM · Integrity Monitoring) · OS Login · satisfiesPzi=true · goog-terraform-provisioned</div>
        <div class="k">gce plumbing</div><div class="v">onHostMaintenance=MIGRATE · STANDARD tier · IPV4_ONLY · ZonalOnly DNS · GVNIC · VIRTIO_SCSI_MULTIQUEUE · SEV_LIVE_MIGRATABLE_V2 · SUSPEND_SAFE_FPR</div>
        <div class="k">cgroup memory</div><div class="v">{{.Runtime.CgroupMemory.Summary}}</div>
        <div class="k">go heap</div><div class="v">{{.Runtime.HeapAllocHuman}} alloc / {{.Runtime.HeapSysHuman}} sys · {{.Runtime.Goroutines}} goroutines · {{.Runtime.GCCycles}} gc</div>
        <div class="k">uptime / reqs</div><div class="v">{{.Runtime.Uptime}} · {{.Runtime.RequestsTotal}} served</div>
        <div class="k">runtime</div><div class="v">{{.Binary.GoVersion}} ({{.Binary.GOOS}}/{{.Binary.GOARCH}} · cgo={{.Binary.CGOEnabled}})</div>
        <div class="k">binary</div><div class="v">{{.Binary.Path}} · {{.Binary.SizeHuman}} ({{.Binary.SizeBytes}} B) · sha256 {{.Binary.SHA256Short}}</div>
      </div>
    </div>
    {{- end}}

    {{- if eq .Resolved.State.FactorizerPlacement "bottom"}}
      {{- template "factorizer" .}}
    {{- end}}

    {{- if not .Resolved.State.HideLinks}}
    <h2>links</h2>
    <ul>
      <li><a href="https://status.jordan-lenchitz.org">status.jordan-lenchitz.org</a> <span class="desc">(gatus uptime)</span></li>
      <li><a href="https://resume.jordanlenchitz.org">resume.jordanlenchitz.org</a> <span class="desc">(resume)</span></li>
      <li><a href="https://jordanlenchitz.fyi">jordanlenchitz.fyi</a> <span class="desc">(2d collatz tree)</span></li>
      <li><a href="https://jordanlenchitz.fyi/3D">jordanlenchitz.fyi/3D</a> <span class="desc">(3d collatz tree)</span></li>
      <li><a href="https://jordanlenchitz.xyz">jordanlenchitz.xyz</a> <span class="desc">(fun / chaos)</span></li>
    </ul>
    {{- end}}

    <div class="footer">
      <span>stdlib-only go static binary on distroless/static</span>
      <span><a href="/meta">/meta</a> · {{if .Resolved.State.FactorizerEnabled}}<a href="/factor">/factor</a> · {{end}}<a href="/healthz">/healthz</a></span>
    </div>
  </main>
  {{- if .Resolved.State.FactorizerEnabled}}
  <script>
    (function() {
      var nEl = document.getElementById('factor-n');
      var resEl = document.getElementById('factor-result');
      var metaEl = document.getElementById('factor-meta');
      var lastEl = document.getElementById('factor-last');
      var secEl = document.getElementById('factor-section');
      if (!nEl || !resEl) return;

      function commas(s) {
        return String(s || '').replace(/\B(?=(\d{3})+(?!\d))/g, ',');
      }
      function fmtSec(ms) {
        return (Math.max(0, ms || 0) / 1000).toFixed(1) + 's';
      }
      var dots = 0;
      var lastData = null;

      function render(d) {
        lastData = d;
        if (!d.enabled) {
          if (secEl) secEl.style.display = 'none';
          return;
        }
        if (secEl) secEl.style.display = '';
        nEl.textContent = d.n ? String(d.n) : 'generating semiprime...';
        if (d.status === 'solved' && d.p && d.q) {
          resEl.className = 'factor-result solved';
          resEl.textContent = '= ' + d.p + ' \u00d7 ' + d.q + '  (' + fmtSec(d.elapsed_ms) + ')';
        } else {
          resEl.className = 'factor-result';
          dots = (dots % 3) + 1;
          var ellipsis = '.'.repeat(dots);
          resEl.textContent = 'thinking' + ellipsis + ' (' + fmtSec(d.elapsed_ms) + ')';
        }
        var parts = [];
        if (d.bits) parts.push(d.bits + '-bit semiprime');
        parts.push('difficulty ' + (d.difficulty || 'medium'));
        if (d.iterations) parts.push(commas(d.iterations) + ' steps');
        if (d.solved_count) parts.push(d.solved_count + ' solved');
        metaEl.textContent = parts.join(' \u00b7 ');

        if (lastEl) {
          if (d.status !== 'solved' && d.history && d.history.length) {
            var item = d.history[0];
            lastEl.style.display = '';
            lastEl.textContent = '';
            lastEl.appendChild(document.createTextNode('last solved: '));
            var sp = document.createElement('span');
            sp.className = 'fh-eq';
            sp.textContent = String(item.n);
            lastEl.appendChild(sp);
            lastEl.appendChild(document.createTextNode(' = ' + item.p + ' \u00d7 ' + item.q + ' (' + fmtSec(item.duration_ms) + ')'));
          } else {
            lastEl.style.display = 'none';
          }
        }
      }

      function poll() {
        fetch('/factor', { cache: 'no-store' })
          .then(function(r) { return r.ok ? r.json() : null; })
          .then(function(d) { if (d) render(d); })
          .catch(function() {});
      }
      poll();
      setInterval(poll, 1500);
    })();
  </script>
  {{- end}}
</body>
</html>`

const adminHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>admin | edge-k3s</title>
  {{- if .AdminGoogleFontsURL}}
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="{{.AdminGoogleFontsURL}}">
  {{- end}}
  <style>
    :root {
      color-scheme: {{.Resolved.ColorScheme}};
      --bg: {{.Resolved.Bg}};
      --surface: {{.Resolved.Surface}};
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
      font-size: 1.03rem;
    }
    main { max-width: 780px; margin: 0 auto; }
    header { display: flex; justify-content: space-between; align-items: baseline; flex-wrap: wrap; gap: 0.5rem; margin-bottom: 0.4rem; }
    h1 { font-size: 1.6rem; font-weight: 500; color: var(--heading); margin: 0; }
    h2 { font-size: 1.06rem; font-weight: 500; color: var(--muted); margin: 1.6rem 0 0.55rem; }
    .subhead { font-size: 0.84rem; color: var(--subtle); text-transform: uppercase; letter-spacing: 0.08em; margin: 0.75rem 0 0.45rem; }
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
      font-size: 0.84rem;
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
      gap: 0.55rem;
    }
    .grid.fonts {
      grid-template-columns: repeat(auto-fill, minmax(215px, 1fr));
    }
    .grid.compact {
      grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    }
    .opt {
      display: flex;
      align-items: center;
      gap: 0.55rem;
      padding: 0.55rem 0.72rem;
      border: 1px solid var(--border);
      border-radius: 6px;
      cursor: pointer;
      transition: border-color 0.15s ease;
      font-size: 0.94rem;
    }
    .opt:has(input:checked) {
      border-color: var(--link);
      box-shadow: inset 0 0 0 1px var(--link);
    }
    .opt input[type="radio"], .opt input[type="checkbox"] { margin: 0; accent-color: var(--link); flex-shrink: 0; }
    .font-card {
      flex-direction: column;
      align-items: flex-start;
      gap: 0.15rem;
    }
    .font-card-top {
      display: flex;
      align-items: center;
      gap: 0.5rem;
      width: 100%;
    }
    .font-sample {
      font-size: 0.84rem;
      color: var(--subtle);
      padding-left: 1.35rem;
    }
    .swatch {
      width: 18px;
      height: 18px;
      border-radius: 4px;
      border: 1px solid rgba(128,128,128,0.45);
      flex-shrink: 0;
    }
    .custom-accent-row {
      margin-top: 0.55rem;
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.65rem;
      padding: 0.55rem 0.75rem;
      border: 1px solid var(--border);
      border-radius: 6px;
      font-size: 0.94rem;
    }
    .custom-accent-row:has(input[type="radio"]:checked) {
      border-color: var(--link);
      box-shadow: inset 0 0 0 1px var(--link);
    }
    .custom-accent-row input[type="color"] {
      width: 30px;
      height: 24px;
      border: 1px solid var(--border);
      border-radius: 4px;
      background: transparent;
      padding: 0;
      cursor: pointer;
    }
    input[type="text"], select {
      font-family: inherit;
      font-size: 0.94rem;
      color: var(--fg);
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 6px;
      padding: 0.45rem 0.65rem;
    }
    input[type="text"].hex-in {
      width: 96px;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 0.88rem;
      padding: 0.3rem 0.5rem;
    }
    .field-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
      gap: 0.75rem;
    }
    .field {
      display: flex;
      flex-direction: column;
      gap: 0.3rem;
      font-size: 0.9rem;
      color: var(--muted);
    }
    .field input[type="text"], .field select { width: 100%; }
    .factor-box {
      padding: 0.85rem 1rem;
      border: 1px solid var(--border);
      border-radius: 8px;
      background: var(--surface);
    }
    .toggle-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin-bottom: 0.75rem;
    }
    .toggle-label {
      display: flex;
      align-items: center;
      gap: 0.55rem;
      cursor: pointer;
      color: var(--heading);
      font-weight: 500;
    }
    .toggle-label input { accent-color: var(--link); width: 16px; height: 16px; }
    .actions {
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin-top: 1.5rem;
      align-items: center;
    }
    button {
      font-family: inherit;
      font-size: 0.96rem;
      padding: 0.52rem 1.15rem;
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
    .preview-wrap {
      margin-top: 1.5rem;
      padding: 1.2rem 1.35rem;
      border: 1px solid var(--border);
      border-radius: 8px;
      background-color: var(--bg);
      color: var(--fg);
      font-family: var(--font);
    }
    .preview-banner {
      display: inline-block;
      margin-bottom: 0.55rem;
      padding: 0.14rem 0.6rem;
      font-size: 0.82em;
      border-radius: 999px;
      border: 1px solid var(--link);
      color: var(--link);
    }
    .preview-wrap h3 { margin: 0 0 0.25rem; font-weight: 500; color: var(--heading); font-size: 1.3em; }
    .preview-wrap p { margin: 0 0 0.75rem; font-size: 0.95em; color: var(--muted); }
    .preview-panel {
      margin: 0.65rem 0;
      padding: 0.45rem 0.85rem;
      border-left: 2px solid var(--border);
      font-size: 0.9em;
    }
    .preview-factor {
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 0.85em;
    }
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
    <p>live theme &amp; hub controls for <a href="https://edge.jordan-lenchitz.org" target="_blank" rel="noopener">edge.jordan-lenchitz.org</a> and <a href="https://k3s.jordan-lenchitz.org" target="_blank" rel="noopener">k3s.jordan-lenchitz.org</a>. changes apply immediately in memory on pod {{.Pod.Name}}.</p>

    {{if .Saved}}<div class="notice">Settings saved and live on the hub.</div>{{end}}
    {{if .Reset}}<div class="notice">Settings reset to default (GitHub Dark + EB Garamond, factorizer off).</div>{{end}}

    <form method="post" action="/theme" id="theme-form">
      <input type="hidden" name="form_full" value="1">

      <h2>color palette</h2>
      <div class="subhead">dark</div>
      <div class="grid">
        {{range .DarkPalettes}}
        <label class="opt">
          <input type="radio" name="palette" value="{{.ID}}" data-bg="{{.Bg}}" data-surface="{{.Surface}}" data-fg="{{.Fg}}" data-heading="{{.Heading}}" data-muted="{{.Muted}}" data-link="{{.Link}}" data-border="{{.Border}}" {{if eq $.Resolved.State.Palette .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>
      <div class="subhead">dark roygbiv</div>
      <div class="grid">
        {{range .DarkRoygbivPalettes}}
        <label class="opt">
          <input type="radio" name="palette" value="{{.ID}}" data-bg="{{.Bg}}" data-surface="{{.Surface}}" data-fg="{{.Fg}}" data-heading="{{.Heading}}" data-muted="{{.Muted}}" data-link="{{.Link}}" data-border="{{.Border}}" {{if eq $.Resolved.State.Palette .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>
      <div class="subhead">light</div>
      <div class="grid">
        {{range .LightPalettes}}
        <label class="opt">
          <input type="radio" name="palette" value="{{.ID}}" data-bg="{{.Bg}}" data-surface="{{.Surface}}" data-fg="{{.Fg}}" data-heading="{{.Heading}}" data-muted="{{.Muted}}" data-link="{{.Link}}" data-border="{{.Border}}" {{if eq $.Resolved.State.Palette .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>
      <div class="subhead">light roygbiv</div>
      <div class="grid">
        {{range .LightRoygbivPalettes}}
        <label class="opt">
          <input type="radio" name="palette" value="{{.ID}}" data-bg="{{.Bg}}" data-surface="{{.Surface}}" data-fg="{{.Fg}}" data-heading="{{.Heading}}" data-muted="{{.Muted}}" data-link="{{.Link}}" data-border="{{.Border}}" {{if eq $.Resolved.State.Palette .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>
      <div class="subhead">high contrast (wcag aaa)</div>
      <div class="grid">
        {{range .HighContrastPalettes}}
        <label class="opt">
          <input type="radio" name="palette" value="{{.ID}}" data-bg="{{.Bg}}" data-surface="{{.Surface}}" data-fg="{{.Fg}}" data-heading="{{.Heading}}" data-muted="{{.Muted}}" data-link="{{.Link}}" data-border="{{.Border}}" {{if eq $.Resolved.State.Palette .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>

      <h2>font family</h2>
      <div class="grid fonts">
        {{range .Fonts}}
        <label class="opt font-card" style="{{.FontCSS}}">
          <span class="font-card-top">
            <input type="radio" name="font" value="{{.ID}}" data-stack="{{.Stack}}" {{if eq $.Resolved.State.Font .ID}}checked{{end}}>
            <span>{{.Label}}</span>
          </span>
          <span class="font-sample">The quick brown fox · 0123</span>
        </label>
        {{end}}
      </div>

      <h2>link / accent color</h2>
      <div class="grid compact">
        {{range .Accents}}
        <label class="opt">
          <input type="radio" name="accent" value="{{.ID}}" data-color="{{.Color}}" {{if eq $.Resolved.State.Accent .ID}}checked{{end}}>
          <span class="swatch" style="{{.SwatchCSS}}"></span>
          <span>{{.Label}}</span>
        </label>
        {{end}}
      </div>
      <label class="custom-accent-row">
        <input type="radio" name="accent" value="custom" id="accent-custom-radio" {{if eq .Resolved.State.Accent "custom"}}checked{{end}}>
        <span>Custom Hex</span>
        <input type="color" id="accent-color-picker" value="{{if .Resolved.State.CustomAccent}}{{.Resolved.State.CustomAccent}}{{else}}#79c0ff{{end}}">
        <input type="text" class="hex-in" name="custom_accent" id="accent-hex-input" value="{{if .Resolved.State.CustomAccent}}{{.Resolved.State.CustomAccent}}{{else}}#79c0ff{{end}}" placeholder="#79c0ff" maxlength="7">
      </label>

      <h2>layout &amp; atmosphere</h2>
      <div class="field-grid">
        <label class="field">
          <span>reading width</span>
          <select name="width">
            {{range .Widths}}<option value="{{.ID}}" data-val="{{.Value}}" {{if eq $.Resolved.State.Width .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </label>
        <label class="field">
          <span>text scale</span>
          <select name="scale">
            {{range .Scales}}<option value="{{.ID}}" data-val="{{.Value}}" {{if eq $.Resolved.State.Scale .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </label>
        <label class="field">
          <span>panel style</span>
          <select name="panel_style">
            {{range .PanelStyles}}<option value="{{.ID}}" {{if eq $.Resolved.State.PanelStyle .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </label>
        <label class="field">
          <span>background texture</span>
          <select name="texture">
            {{range .Textures}}<option value="{{.ID}}" {{if eq $.Resolved.State.Texture .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </label>
        <label class="field">
          <span>heading style</span>
          <select name="heading_style">
            {{range .HeadingStyles}}<option value="{{.ID}}" {{if eq $.Resolved.State.HeadingStyle .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </label>
        <label class="field">
          <span>link underline</span>
          <select name="link_style">
            {{range .LinkStyles}}<option value="{{.ID}}" {{if eq $.Resolved.State.LinkStyle .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </label>
      </div>

      <h2>live semiprime factorizer (products of primes)</h2>
      <div class="factor-box">
        <div class="toggle-row">
          <label class="toggle-label">
            <input type="checkbox" name="factorizer_enabled" value="1" id="factorizer-toggle" {{if .Resolved.State.FactorizerEnabled}}checked{{end}}>
            <span>Run throttled semiprime factorizer on hub</span>
          </label>
          <span class="badge">{{.Factor.Status}}{{if .Factor.SolvedCount}} · {{.Factor.SolvedCount}} solved{{end}}</span>
        </div>
        <div class="field-grid">
          <label class="field">
            <span>difficulty</span>
            <select name="factorizer_difficulty">
              {{range .Difficulties}}<option value="{{.ID}}" {{if eq $.Resolved.State.FactorizerDifficulty .ID}}selected{{end}}>{{.Label}}</option>{{end}}
            </select>
          </label>
          <label class="field">
            <span>hub placement</span>
            <select name="factorizer_placement">
              {{range .Placements}}<option value="{{.ID}}" {{if eq $.Resolved.State.FactorizerPlacement .ID}}selected{{end}}>{{.Label}}</option>{{end}}
            </select>
          </label>
        </div>
      </div>

      <h2>hub content &amp; sections</h2>
      <div class="field-grid">
        <label class="field">
          <span>status banner pill (optional)</span>
          <input type="text" name="status_banner" id="status-banner-in" value="{{.Resolved.State.StatusBanner}}" maxlength="140" placeholder="e.g. currently tinkering on k3s">
        </label>
        <label class="field">
          <span>custom tagline (blank = default)</span>
          <input type="text" name="custom_tagline" id="tagline-in" value="{{.Resolved.State.CustomTagline}}" maxlength="240" placeholder="served from a single gcp always-free e2-micro vm...">
        </label>
      </div>
      <div class="subhead">hide sections</div>
      <div class="grid compact">
        <label class="opt"><input type="checkbox" name="hide_trace" value="1" {{if .Resolved.State.HideTrace}}checked{{end}}><span>Hide request trace</span></label>
        <label class="opt"><input type="checkbox" name="hide_how" value="1" {{if .Resolved.State.HideHow}}checked{{end}}><span>Hide 0-ports info</span></label>
        <label class="opt"><input type="checkbox" name="hide_self" value="1" {{if .Resolved.State.HideSelf}}checked{{end}}><span>Hide self-inspection</span></label>
        <label class="opt"><input type="checkbox" name="hide_links" value="1" {{if .Resolved.State.HideLinks}}checked{{end}}><span>Hide links</span></label>
      </div>

      <div class="preview-wrap" id="preview">
        <div class="preview-banner" id="preview-banner" style="display:none"></div>
        <h3 id="preview-h3">edge-k3s live preview</h3>
        <p id="preview-tagline">served from a single gcp always-free e2-micro vm running k3s, flux gitops, and a zero-port cloudflare tunnel.</p>
        <div class="preview-panel" id="preview-panel">
          <div id="preview-panel-text">you (US) -&gt; cloudflare edge -&gt; outbound tunnel -&gt; ClusterIP hub:8080</div>
        </div>
        <div class="preview-panel preview-factor" id="preview-factor" style="display:none">
          <div>18446744073709551617</div>
          <div id="preview-factor-res">= 4294967291 &times; 4294967311 (thinking... -&gt; solved)</div>
        </div>
        <a id="preview-link" href="https://edge.jordan-lenchitz.org" target="_blank" rel="noopener">open live hub &rarr;</a>
      </div>

      <div class="actions">
        <button type="submit">Apply to Live Hub</button>
        <button type="button" class="secondary" id="surprise-btn">Surprise Me</button>
      </div>
    </form>

    <form method="post" action="/theme/reset" style="margin-top:0.65rem;">
      <button type="submit" class="secondary">Reset to Default</button>
    </form>

    <div class="footer">
      <span>{{if .Resolved.State.UpdatedAt}}last updated {{.Resolved.State.UpdatedAt}} by {{.Resolved.State.UpdatedBy}}{{else}}using default theme{{end}}</span>
      <span><a href="/theme">/theme</a> · <a href="/factor">/factor</a> · <a href="/meta">/meta</a> · <a href="/healthz">/healthz</a></span>
    </div>
  </main>
  <script>
    (function() {
      var form = document.getElementById('theme-form');
      var preview = document.getElementById('preview');
      var previewH3 = document.getElementById('preview-h3');
      var previewTagline = document.getElementById('preview-tagline');
      var previewBanner = document.getElementById('preview-banner');
      var previewPanel = document.getElementById('preview-panel');
      var previewFactor = document.getElementById('preview-factor');
      var previewFactorRes = document.getElementById('preview-factor-res');
      var previewLink = document.getElementById('preview-link');
      var picker = document.getElementById('accent-color-picker');
      var hexIn = document.getElementById('accent-hex-input');
      var customRadio = document.getElementById('accent-custom-radio');
      var defaultTagline = 'served from a single gcp always-free e2-micro vm (1 gb ram) running k3s, flux gitops, and a zero-port cloudflare tunnel.';

      picker.addEventListener('input', function() {
        hexIn.value = picker.value;
        customRadio.checked = true;
        updatePreview();
      });
      hexIn.addEventListener('input', function() {
        var v = hexIn.value.trim();
        if (/^#[0-9a-fA-F]{6}$/.test(v)) {
          picker.value = v;
          customRadio.checked = true;
          updatePreview();
        }
      });

      function updatePreview() {
        var p = form.querySelector('input[name="palette"]:checked');
        var f = form.querySelector('input[name="font"]:checked');
        var a = form.querySelector('input[name="accent"]:checked');
        if (!p || !f || !a) return;

        var link = p.dataset.link;
        if (a.value === 'custom' && /^#[0-9a-fA-F]{6}$/.test(hexIn.value.trim())) {
          link = hexIn.value.trim();
        } else if (a.dataset.color) {
          link = a.dataset.color;
        }

        var bg = p.dataset.bg;
        var surface = p.dataset.surface;
        var border = p.dataset.border;
        var panelStyle = form.querySelector('select[name="panel_style"]').value;
        var texture = form.querySelector('select[name="texture"]').value;
        var hStyle = form.querySelector('select[name="heading_style"]').value;
        var lStyle = form.querySelector('select[name="link_style"]').value;
        var scaleSel = form.querySelector('select[name="scale"]');
        var scaleVal = scaleSel.options[scaleSel.selectedIndex].dataset.val || '1.08rem';

        preview.style.backgroundColor = bg;
        preview.style.color = p.dataset.fg;
        preview.style.borderColor = border;
        preview.style.fontFamily = f.dataset.stack;
        preview.style.fontSize = scaleVal;

        if (texture === 'dots') {
          preview.style.backgroundImage = 'radial-gradient(' + border + ' 1px, transparent 1px)';
          preview.style.backgroundSize = '18px 18px';
        } else if (texture === 'grid') {
          preview.style.backgroundImage = 'linear-gradient(to right, ' + border + '55 1px, transparent 1px), linear-gradient(to bottom, ' + border + '55 1px, transparent 1px)';
          preview.style.backgroundSize = '24px 24px';
        } else if (texture === 'glow') {
          preview.style.backgroundImage = 'radial-gradient(ellipse 80% 50% at 50% -10%, ' + link + '30, transparent 70%)';
          preview.style.backgroundSize = 'auto';
        } else if (texture === 'scanlines') {
          preview.style.backgroundImage = 'repeating-linear-gradient(to bottom, transparent 0px, transparent 3px, ' + border + '44 3px, ' + border + '44 4px)';
          preview.style.backgroundSize = 'auto';
        } else {
          preview.style.backgroundImage = 'none';
        }

        previewH3.style.color = p.dataset.heading;
        previewH3.style.fontStyle = hStyle === 'italic' ? 'italic' : 'normal';
        previewH3.style.textTransform = hStyle === 'uppercase' ? 'uppercase' : 'none';
        previewH3.style.letterSpacing = hStyle === 'uppercase' ? '0.07em' : 'normal';
        previewH3.style.fontFamily = hStyle === 'mono' ? 'ui-monospace, SFMono-Regular, Menlo, monospace' : 'inherit';

        previewTagline.style.color = p.dataset.muted;
        var customTag = document.getElementById('tagline-in').value.trim();
        previewTagline.textContent = customTag || defaultTagline;

        var bannerVal = document.getElementById('status-banner-in').value.trim();
        if (bannerVal) {
          previewBanner.style.display = 'inline-block';
          previewBanner.textContent = bannerVal;
          previewBanner.style.color = link;
          previewBanner.style.borderColor = link;
        } else {
          previewBanner.style.display = 'none';
        }

        [previewPanel, previewFactor].forEach(function(el) {
          el.style.border = 'none';
          el.style.background = 'transparent';
          el.style.borderRadius = '0';
          el.style.padding = '0.35rem 0.85rem';
          if (panelStyle === 'left-bar') {
            el.style.borderLeft = '2px solid ' + border;
          } else if (panelStyle === 'card') {
            el.style.border = '1px solid ' + border;
            el.style.background = surface;
            el.style.borderRadius = '7px';
            el.style.padding = '0.6rem 0.85rem';
          } else if (panelStyle === 'technical') {
            el.style.border = '1px dashed ' + border;
            el.style.borderRadius = '4px';
            el.style.padding = '0.5rem 0.85rem';
          } else {
            el.style.padding = '0.15rem 0';
          }
        });

        var factorOn = document.getElementById('factorizer-toggle').checked;
        previewFactor.style.display = factorOn ? 'block' : 'none';
        previewFactorRes.style.color = link;

        previewLink.style.color = link;
        previewLink.style.textDecoration = lStyle === 'always' ? 'underline' : (lStyle === 'dotted' ? 'underline dotted' : 'none');
      }

      document.getElementById('surprise-btn').addEventListener('click', function() {
        function pickRadio(name) {
          var list = form.querySelectorAll('input[name="' + name + '"]');
          if (!list.length) return;
          list[Math.floor(Math.random() * list.length)].checked = true;
        }
        function pickSelect(name) {
          var sel = form.querySelector('select[name="' + name + '"]');
          if (!sel || !sel.options.length) return;
          sel.selectedIndex = Math.floor(Math.random() * sel.options.length);
        }
        pickRadio('palette');
        pickRadio('font');
        var presetAccents = form.querySelectorAll('input[name="accent"]:not(#accent-custom-radio)');
        if (presetAccents.length) {
          presetAccents[Math.floor(Math.random() * presetAccents.length)].checked = true;
        }
        pickSelect('panel_style');
        pickSelect('texture');
        pickSelect('heading_style');
        pickSelect('link_style');
        updatePreview();
      });

      form.addEventListener('change', updatePreview);
      form.addEventListener('input', updatePreview);
      updatePreview();
    })();
  </script>
</body>
</html>`
