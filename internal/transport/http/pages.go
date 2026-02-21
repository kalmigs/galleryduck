package server

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"galleryduck/internal/netinfo"
	"galleryduck/internal/qr"
)

type settingsViewData struct {
	ConfigPath    string
	LibraryPaths  string
	Theme         string
	DefaultSort   string
	DefaultView   string
	Pagination    string
	SpeedMS       int
	Transition    string
	Autoplay      bool
	Loop          bool
	MediaCount    int
	LocalURL      string
	LANURL        string
	LANQRSVG      template.URL
	Saved         bool
	HasError      bool
	ErrorMessage  string
	LibraryCount  int
	RedirectReady bool
}

var homePageTemplate = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>GalleryDuck</title>
  <link href="/assets/css/output.css" rel="stylesheet">
</head>
<body class="bg-slate-100 text-slate-900">
  <main class="max-w-3xl mx-auto p-6 space-y-4">
    <h1 class="text-3xl font-bold">GalleryDuck</h1>
    <p class="text-slate-600">Phase 1 foundation is active.</p>
    <div class="rounded-xl border p-4 bg-white">
      <p>Indexed media files: <strong>{{ .MediaCount }}</strong></p>
      <p>Library paths: <strong>{{ .LibraryCount }}</strong></p>
    </div>
    <a class="inline-block px-4 py-2 rounded bg-slate-900 text-white" href="/settings">Open Settings</a>
  </main>
</body>
</html>`))

var settingsPageTemplate = template.Must(template.New("settings").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>GalleryDuck Settings</title>
  <link href="/assets/css/output.css" rel="stylesheet">
</head>
<body class="min-h-screen bg-gradient-to-b from-slate-50 to-slate-200 text-slate-900">
  <main class="max-w-6xl mx-auto p-4 md:p-8 space-y-6">
    <header class="rounded-2xl border border-slate-200 bg-white/90 backdrop-blur px-6 py-5 shadow-sm flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
      <div>
        <p class="text-xs font-semibold uppercase tracking-widest text-slate-500">GalleryDuck</p>
        <h1 class="text-3xl md:text-4xl font-black leading-tight">Settings</h1>
        <p class="text-slate-600 text-sm mt-1">Config file: <code class="rounded bg-slate-100 px-1 py-0.5">{{ .ConfigPath }}</code></p>
      </div>
      <a class="inline-flex items-center justify-center rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white hover:bg-slate-700 transition-colors" href="/">Back to Gallery</a>
    </header>

    {{ if .Saved }}
    <div class="rounded-xl border border-emerald-300 bg-emerald-50 p-3 text-emerald-900 shadow-sm">Settings saved.</div>
    {{ end }}
    {{ if .HasError }}
    <div class="rounded-xl border border-red-300 bg-red-50 p-3 text-red-900 shadow-sm">{{ .ErrorMessage }}</div>
    {{ end }}

    <section class="grid gap-4 md:grid-cols-3">
      <article class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm md:col-span-2">
        <h2 class="text-lg font-bold text-slate-900">Runtime</h2>
        <div class="mt-4 grid gap-3 sm:grid-cols-2">
          <div class="rounded-xl bg-slate-100 p-3">
            <p class="text-xs uppercase tracking-wide text-slate-500">Indexed media</p>
            <p class="text-2xl font-black">{{ .MediaCount }}</p>
          </div>
          <div class="rounded-xl bg-slate-100 p-3">
            <p class="text-xs uppercase tracking-wide text-slate-500">Library paths</p>
            <p class="text-2xl font-black">{{ .LibraryCount }}</p>
          </div>
        </div>
        <div class="mt-4 space-y-2 text-sm">
          <p class="text-slate-600">Local URL</p>
          <a class="inline-flex rounded-lg bg-slate-900 px-3 py-1.5 text-white hover:bg-slate-700 transition-colors" href="{{ .LocalURL }}">{{ .LocalURL }}</a>
        </div>
        {{ if .LANURL }}
        <div class="mt-3 space-y-2 text-sm">
          <p class="text-slate-600">LAN URL</p>
          <a class="inline-flex rounded-lg bg-emerald-700 px-3 py-1.5 text-white hover:bg-emerald-600 transition-colors break-all" href="{{ .LANURL }}">{{ .LANURL }}</a>
        </div>
        {{ end }}
      </article>

      <article class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 class="text-lg font-bold text-slate-900">QR Connect</h2>
        {{ if .LANQRSVG }}
        <p class="text-sm text-slate-600 mt-1">Scan on mobile to open GalleryDuck on this LAN URL.</p>
        <div class="mt-4 rounded-xl border border-slate-200 bg-white p-3">
          <img src="{{ .LANQRSVG }}" alt="LAN URL QR code" class="w-full h-auto rounded-md" />
        </div>
        {{ else }}
        <p class="text-sm text-slate-600 mt-2">LAN QR unavailable. Connect to Wi-Fi and retry.</p>
        {{ end }}
      </article>
    </section>

    <form method="post" action="/settings" class="rounded-2xl border border-slate-200 bg-white p-5 md:p-6 shadow-sm space-y-6">
      <div>
        <h2 class="text-lg font-bold text-slate-900">Config</h2>
        <p class="text-sm text-slate-600 mt-1">Update library paths and defaults. One path per line.</p>
      </div>

      <label class="block">
        <span class="text-sm font-semibold text-slate-700">Library paths</span>
        <textarea name="library_paths" rows="6" class="mt-2 w-full rounded-xl border border-slate-300 bg-slate-50 p-3 font-mono text-sm text-slate-900 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">{{ .LibraryPaths }}</textarea>
      </label>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <label class="block">
          <span class="text-sm font-semibold text-slate-700">Theme</span>
          <select name="theme" class="mt-2 w-full rounded-xl border border-slate-300 bg-white p-2.5 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">
            <option value="system" {{ if eq .Theme "system" }}selected{{ end }}>system</option>
            <option value="light" {{ if eq .Theme "light" }}selected{{ end }}>light</option>
            <option value="dark" {{ if eq .Theme "dark" }}selected{{ end }}>dark</option>
          </select>
        </label>
        <label class="block">
          <span class="text-sm font-semibold text-slate-700">Pagination mode</span>
          <select name="pagination_mode" class="mt-2 w-full rounded-xl border border-slate-300 bg-white p-2.5 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">
            <option value="page" {{ if eq .Pagination "page" }}selected{{ end }}>page</option>
            <option value="endless" {{ if eq .Pagination "endless" }}selected{{ end }}>endless</option>
          </select>
        </label>
        <label class="block">
          <span class="text-sm font-semibold text-slate-700">Default sort</span>
          <input name="default_sort" value="{{ .DefaultSort }}" class="mt-2 w-full rounded-xl border border-slate-300 bg-white p-2.5 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">
        </label>
        <label class="block">
          <span class="text-sm font-semibold text-slate-700">Default view</span>
          <input name="default_view" value="{{ .DefaultView }}" class="mt-2 w-full rounded-xl border border-slate-300 bg-white p-2.5 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">
        </label>
      </div>

      <fieldset class="rounded-2xl border border-slate-200 bg-slate-50 p-4 space-y-4">
        <legend class="px-2 text-sm font-semibold text-slate-700">Slideshow defaults</legend>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <label class="block">
            <span class="text-sm font-semibold text-slate-700">Speed (ms)</span>
            <input type="number" min="500" step="100" name="speed_ms" value="{{ .SpeedMS }}" class="mt-2 w-full rounded-xl border border-slate-300 bg-white p-2.5 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">
          </label>
          <label class="block">
            <span class="text-sm font-semibold text-slate-700">Transition</span>
            <input name="transition" value="{{ .Transition }}" class="mt-2 w-full rounded-xl border border-slate-300 bg-white p-2.5 focus:border-slate-500 focus:ring-2 focus:ring-slate-300">
          </label>
          <label class="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-white p-3">
            <input class="size-4" type="checkbox" name="autoplay" value="1" {{ if .Autoplay }}checked{{ end }}>
            <span class="text-sm font-medium">Autoplay</span>
          </label>
          <label class="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-white p-3">
            <input class="size-4" type="checkbox" name="loop" value="1" {{ if .Loop }}checked{{ end }}>
            <span class="text-sm font-medium">Loop</span>
          </label>
        </div>
      </fieldset>

      <div class="flex items-center justify-end">
        <button class="inline-flex items-center justify-center rounded-xl bg-slate-900 px-5 py-2.5 text-sm font-semibold text-white hover:bg-slate-700 transition-colors" type="submit">Save settings</button>
      </div>
    </form>
  </main>
</body>
</html>`))

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if s.gallery != nil && s.gallery.NeedsSetup() {
		http.Redirect(w, r, "/settings", http.StatusFound)
		return
	}

	data := struct {
		MediaCount   int
		LibraryCount int
	}{
		MediaCount:   s.mediaCount(),
		LibraryCount: s.libraryCount(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := homePageTemplate.Execute(w, data); err != nil {
		http.Error(w, "failed to render page", http.StatusInternalServerError)
	}
}

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.renderSettingsPage(w, r, "", false)
	case http.MethodPost:
		s.handleSettingsSave(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSettingsSave(w http.ResponseWriter, r *http.Request) {
	if s.gallery == nil {
		http.Error(w, "gallery service unavailable", http.StatusServiceUnavailable)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderSettingsPage(w, r, "invalid form data", false)
		return
	}

	cfg := s.gallery.Config()
	cfg.LibraryPaths = splitLines(r.FormValue("library_paths"))
	cfg.Theme = strings.TrimSpace(r.FormValue("theme"))
	cfg.DefaultSort = strings.TrimSpace(r.FormValue("default_sort"))
	cfg.DefaultView = strings.TrimSpace(r.FormValue("default_view"))
	cfg.PaginationMode = strings.TrimSpace(r.FormValue("pagination_mode"))
	cfg.Slideshow.Transition = strings.TrimSpace(r.FormValue("transition"))
	cfg.Slideshow.Autoplay = r.FormValue("autoplay") == "1"
	cfg.Slideshow.Loop = r.FormValue("loop") == "1"

	if speed := strings.TrimSpace(r.FormValue("speed_ms")); speed != "" {
		var parsed int
		_, _ = fmt.Sscanf(speed, "%d", &parsed)
		if parsed > 0 {
			cfg.Slideshow.SpeedMS = parsed
		}
	}

	if err := s.gallery.UpdateConfig(cfg); err != nil {
		s.renderSettingsPage(w, r, err.Error(), false)
		return
	}
	http.Redirect(w, r, "/settings?saved=1", http.StatusSeeOther)
}

func (s *Server) renderSettingsPage(w http.ResponseWriter, r *http.Request, errMessage string, saved bool) {
	if s.gallery == nil {
		http.Error(w, "gallery service unavailable", http.StatusServiceUnavailable)
		return
	}

	cfg := s.gallery.Config()
	localURL, lanURL, hasLAN := netinfo.URLs(fmt.Sprintf(":%d", s.port))
	lanQRSVG := template.URL("")
	if hasLAN {
		if svgDataURI, err := qr.SVGDataURI(lanURL, 8); err == nil {
			lanQRSVG = template.URL(svgDataURI)
		}
	}

	data := settingsViewData{
		ConfigPath:    s.gallery.ConfigPath(),
		LibraryPaths:  strings.Join(cfg.LibraryPaths, "\n"),
		Theme:         cfg.Theme,
		DefaultSort:   cfg.DefaultSort,
		DefaultView:   cfg.DefaultView,
		Pagination:    cfg.PaginationMode,
		SpeedMS:       cfg.Slideshow.SpeedMS,
		Transition:    cfg.Slideshow.Transition,
		Autoplay:      cfg.Slideshow.Autoplay,
		Loop:          cfg.Slideshow.Loop,
		MediaCount:    s.gallery.MediaCount(),
		LocalURL:      localURL,
		LANURL:        lanURL,
		LANQRSVG:      lanQRSVG,
		Saved:         saved || r.URL.Query().Get("saved") == "1",
		HasError:      errMessage != "",
		ErrorMessage:  errMessage,
		LibraryCount:  len(cfg.LibraryPaths),
		RedirectReady: s.gallery.NeedsSetup(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := settingsPageTemplate.Execute(w, data); err != nil {
		http.Error(w, "failed to render settings", http.StatusInternalServerError)
	}
}

func splitLines(value string) []string {
	raw := strings.Split(value, "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return out
}

func (s *Server) mediaCount() int {
	if s.gallery == nil {
		return 0
	}
	return s.gallery.MediaCount()
}

func (s *Server) libraryCount() int {
	if s.gallery == nil {
		return 0
	}
	return len(s.gallery.Config().LibraryPaths)
}
