package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	pageHTML := fmt.Sprintf(`<!doctype html>
<html lang="id">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>KilatEdge Router — High-Throughput Telemetry &amp; Webhook Gateway</title>
    <style>
      * { box-sizing: border-box; }
      body {
        margin: 0; min-height: 100vh; font-family: system-ui, sans-serif;
        background: #060a14; color: #f1f5f9;
        background-image: linear-gradient(to right, rgba(56,189,248,0.06) 1px, transparent 1px), linear-gradient(to bottom, rgba(56,189,248,0.06) 1px, transparent 1px);
        background-size: 46px 46px;
      }
      .wrap { max-width: 1040px; margin: 0 auto; padding: 0 1.5rem 4rem; }
      header { border-bottom: 1px solid rgba(56,189,248,0.2); background: rgba(6,10,20,0.9); }
      .nav { max-width: 1040px; margin: 0 auto; padding: 0 1.5rem; height: 64px; display: flex; align-items: center; justify-content: space-between; }
      .eyebrow { font-family: monospace; font-size: 11px; letter-spacing: 0.1em; text-transform: uppercase; color: #38bdf8; }
      .hero { display: grid; grid-template-columns: repeat(auto-fit, minmax(290px, 1fr)); gap: 2rem; align-items: center; padding-top: 3.5rem; }
      h1 { font-size: clamp(2rem, 4.5vw, 3.2rem); line-height: 1.08; margin: 12px 0; }
      .panel { border: 1px solid rgba(56,189,248,0.25); border-radius: 16px; padding: 1.5rem; background: #0c1424; }
      .btn { border: 0; border-radius: 10px; padding: 0.68rem 1.15rem; background: #38bdf8; color: #060a14; font-weight: 700; cursor: pointer; }
      pre { background: #04070e; border: 1px solid rgba(255,255,255,0.1); border-radius: 12px; padding: 1rem; overflow-x: auto; font-size: 12px; color: #7dd3fc; }
      @keyframes packet-flow { from { stroke-dashoffset: 220; } to { stroke-dashoffset: 0; } }
      .packet-beam { stroke-dasharray: 42 178; animation: packet-flow 2s linear infinite; }
    </style>
  </head>
  <body>
    <header>
      <div class="nav">
        <strong>KilatEdge Telemetry Router</strong>
        <span class="eyebrow">Go 1.24 · Mode SERVER (Dockerfile · Port %s)</span>
      </div>
    </header>
    <main class="wrap">
      <section class="hero">
        <div>
          <span class="eyebrow stagger">Edge Webhook &amp; Metric Ingestion</span>
          <h1 class="stagger">Routing paket event dengan <span style="color:#38bdf8;">latensi sub-milidetik.</span></h1>
          <p class="stagger" style="color:#94a3b8; line-height:1.65;">
            Binary Go statis berjalan di Alpine container ringan tanpa Node.js pada port kustom %s.
          </p>
          <div class="stagger" style="margin-top:1.25rem; display:flex; gap:12px; align-items:center;">
            <button id="metrics-btn" type="button" class="btn">Panggil GET /api/metrics →</button>
            <a href="/api/metrics" style="color:#7dd3fc; font-size:13px;">Buka JSON</a>
          </div>
        </div>
        <div class="panel stagger">
          <div style="display:flex; justify-content:space-between; font-family:monospace; font-size:11px; color:#94a3b8;">
            <span>EDGE ROUTER MESH</span>
            <span style="color:#34d399;">PORT %s</span>
          </div>
          <svg viewBox="0 0 380 155" style="width:100%; margin-top:10px;">
            <path class="draw-line" d="M 25 80 L 140 80 L 215 35 L 355 35" fill="none" stroke="rgba(56,189,248,0.45)" stroke-width="2" />
            <path class="draw-line" d="M 140 80 L 215 125 L 355 125" fill="none" stroke="rgba(52,211,153,0.45)" stroke-width="2" />
            <path class="packet-beam" d="M 25 80 L 140 80 L 215 35 L 355 35" fill="none" stroke="#38bdf8" stroke-width="3" stroke-linecap="round" />
            <circle cx="25" cy="80" r="6" fill="#38bdf8" />
            <circle cx="140" cy="80" r="6" fill="#f59e0b" />
            <circle cx="355" cy="35" r="6" fill="#34d399" />
            <circle cx="355" cy="125" r="6" fill="#34d399" />
          </svg>
        </div>
      </section>
      <section class="panel" style="margin-top:2rem;">
        <span class="eyebrow">RESPONS SERVER GO</span>
        <pre id="metrics-out">Klik tombol di atas untuk memanggil GET /api/metrics…</pre>
      </section>
    </main>
    <script src="https://cdn.jsdelivr.net/npm/gsap@3.12.7/dist/gsap.min.js"></script>
    <script type="module">
      if (window.gsap) {
        window.gsap.fromTo('.stagger', { y: 18, opacity: 0 }, { y: 0, opacity: 1, duration: 0.7, stagger: 0.08, ease: 'power3.out' });
        document.querySelectorAll('.draw-line').forEach((p) => { const l = p.getTotalLength(); window.gsap.fromTo(p, { strokeDasharray: l, strokeDashoffset: l }, { strokeDashoffset: 0, duration: 1.5 }); });
      }
      let animateFn = null;
      import('https://cdn.jsdelivr.net/npm/motion@11.13.5/+esm').then((m) => { animateFn = m.animate; }).catch(() => {});
      const out = document.getElementById('metrics-out');
      document.getElementById('metrics-btn')?.addEventListener('click', async () => {
        const res = await fetch('/api/metrics', { cache: 'no-store' });
        out.textContent = JSON.stringify(await res.json(), null, 2);
        if (animateFn) animateFn(out, { scale: [0.98, 1] }, { duration: 0.25 });
      });
    </script>
  </body>
</html>`, port, port, port)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":         true,
			"service":    "kilatedge-router",
			"runtime":    runtime.Version(),
			"goroutines": runtime.NumGoroutine(),
			"port":       port,
			"region":     os.Getenv("EDGE_REGION"),
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
		})
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pageHTML))
	})

	fmt.Printf("KilatEdge Go server listening on 0.0.0.0:%s\n", port)
	if err := http.ListenAndServe("0.0.0.0:"+port, mux); err != nil {
		panic(err)
	}
}
