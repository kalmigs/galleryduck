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
  <link rel="icon" type="image/x-icon" href="/favicon.ico">
  <link rel="shortcut icon" type="image/x-icon" href="/favicon.ico">
  <link href="/assets/css/output.css" rel="stylesheet">
</head>
<body class="min-h-screen bg-gradient-to-b from-slate-50 to-slate-200 text-slate-900">
  <main class="max-w-7xl mx-auto p-4 md:p-8 space-y-5">
    <header class="rounded-2xl border border-slate-200 bg-white/90 backdrop-blur px-6 py-5 shadow-sm flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
      <div>
        <p class="text-xs font-semibold uppercase tracking-widest text-slate-500">GalleryDuck</p>
        <h1 class="text-3xl md:text-4xl font-black leading-tight">Media Gallery</h1>
        <p class="text-slate-600 text-sm mt-1">Indexed media files: <strong id="stat-count">{{ .MediaCount }}</strong> · Library paths: <strong>{{ .LibraryCount }}</strong></p>
      </div>
      <div class="flex gap-2">
        <button id="rescan-btn" class="rounded-xl bg-emerald-700 px-4 py-2.5 text-sm font-semibold text-white hover:bg-emerald-600 transition-colors">Rescan</button>
        <a class="inline-flex items-center justify-center rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white hover:bg-slate-700 transition-colors" href="/settings">Settings</a>
      </div>
    </header>

    <section class="rounded-2xl border border-slate-200 bg-white p-4 md:p-5 shadow-sm space-y-4">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3">
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Media type</span>
          <select id="filter-type" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5">
            <option value="">All</option>
            <option value="image">Image</option>
            <option value="video">Video</option>
            <option value="audio">Audio</option>
          </select>
        </label>
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Subtype</span>
          <input id="filter-subtype" placeholder="e.g. wav" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5" />
        </label>
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Year</span>
          <input id="filter-year" type="number" min="1900" max="9999" placeholder="YYYY" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5" />
        </label>
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Date</span>
          <input id="filter-date" type="date" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5" />
        </label>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3">
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Search</span>
          <input id="filter-search" placeholder="name or path" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5" />
        </label>
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Sort by</span>
          <select id="sort-by" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5">
            <option value="date">Date</option>
            <option value="name">Name</option>
            <option value="type">Type</option>
            <option value="random">Random</option>
          </select>
        </label>
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">Order</span>
          <select id="sort-order" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5">
            <option value="desc">Desc</option>
            <option value="asc">Asc</option>
          </select>
        </label>
        <label class="block">
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">View</span>
          <select id="view-mode" class="mt-1 w-full rounded-xl border border-slate-300 bg-white p-2.5">
            <option value="grid">Grid</option>
            <option value="list">List</option>
          </select>
        </label>
      </div>

      <div class="flex flex-wrap gap-2">
        <button id="apply-btn" class="rounded-xl bg-slate-900 px-4 py-2 text-sm font-semibold text-white hover:bg-slate-700">Apply</button>
        <button id="reset-btn" class="rounded-xl border border-slate-300 px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100">Reset</button>
      </div>
    </section>

    <section class="rounded-2xl border border-slate-200 bg-white p-4 md:p-5 shadow-sm">
      <div id="media-results" class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4"></div>
      <div id="empty-state" class="hidden py-12 text-center text-slate-500">No media found for current filters.</div>
    </section>

    <section class="flex items-center justify-between rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
      <div class="text-sm text-slate-600">Total: <strong id="total-count">0</strong> · Page <strong id="page-label">1</strong></div>
      <div class="flex gap-2">
        <button id="prev-btn" class="rounded-xl border border-slate-300 px-3 py-1.5 text-sm font-semibold text-slate-700 hover:bg-slate-100">Prev</button>
        <button id="next-btn" class="rounded-xl border border-slate-300 px-3 py-1.5 text-sm font-semibold text-slate-700 hover:bg-slate-100">Next</button>
      </div>
    </section>
  </main>

  <script>
    const state = {
      page: 1,
      pageSize: 24,
    };

    const refs = {
      results: document.getElementById('media-results'),
      empty: document.getElementById('empty-state'),
      total: document.getElementById('total-count'),
      page: document.getElementById('page-label'),
      statCount: document.getElementById('stat-count'),
    };

    function paramsFromUI() {
      return {
        type: document.getElementById('filter-type').value.trim(),
        sub_type: document.getElementById('filter-subtype').value.trim().toLowerCase(),
        year: document.getElementById('filter-year').value.trim(),
        date: document.getElementById('filter-date').value.trim(),
        search: document.getElementById('filter-search').value.trim(),
        sort: document.getElementById('sort-by').value.trim(),
        order: document.getElementById('sort-order').value.trim(),
        page: String(state.page),
        page_size: String(state.pageSize),
      };
    }

    function buildQuery(params) {
      const q = new URLSearchParams();
      Object.entries(params).forEach(([k, v]) => {
        if (v !== '') q.set(k, v);
      });
      return q.toString();
    }

    function mediaCard(item, viewMode) {
      const isGrid = viewMode === 'grid';
      const wrapClass = isGrid ? 'rounded-xl border border-slate-200 bg-slate-50 p-3 space-y-3' : 'rounded-xl border border-slate-200 bg-slate-50 p-3 flex gap-4 items-start';
      const mediaClass = isGrid ? 'w-full h-44 object-cover rounded-lg bg-slate-200' : 'w-40 h-28 object-cover rounded-lg bg-slate-200 shrink-0';
      let mediaTag = '';
      if (item.type === 'image') {
        mediaTag = '<img loading="lazy" src="' + item.src + '" alt="' + item.name + '" class="' + mediaClass + '" />';
      } else if (item.type === 'video') {
        mediaTag = '<video controls preload="metadata" src="' + item.src + '" class="' + mediaClass + '"></video>';
      } else {
        mediaTag = '<audio controls preload="metadata" src="' + item.src + '" class="w-full"></audio>';
      }
      return '<article class="' + wrapClass + '">' +
          (item.type === 'audio' ? '<div class="w-full">' + mediaTag + '</div>' : mediaTag) +
          '<div class="min-w-0">' +
            '<h3 class="font-semibold text-slate-900 truncate" title="' + item.name + '">' + item.name + '</h3>' +
            '<p class="text-xs text-slate-600 mt-1">' + item.type + ' · ' + item.sub_type + '</p>' +
            '<p class="text-xs text-slate-500 mt-1">Date: ' + item.date + '</p>' +
          '</div>' +
        '</article>';
    }

    async function loadMedia() {
      const query = buildQuery(paramsFromUI());
      const res = await fetch('/api/media?' + query);
      const data = await res.json();

      refs.total.textContent = String(data.total || 0);
      refs.statCount.textContent = String(data.total || 0);
      refs.page.textContent = String(state.page);

      const items = data.items || [];
      refs.results.innerHTML = '';
      if (items.length === 0) {
        refs.empty.classList.remove('hidden');
      } else {
        refs.empty.classList.add('hidden');
      }

      const viewMode = document.getElementById('view-mode').value;
      if (viewMode === 'list') {
        refs.results.className = 'space-y-3';
      } else {
        refs.results.className = 'grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4';
      }
      items.forEach(item => {
        refs.results.insertAdjacentHTML('beforeend', mediaCard(item, viewMode));
      });
    }

    async function rescan() {
      const btn = document.getElementById('rescan-btn');
      btn.disabled = true;
      btn.textContent = 'Rescanning...';
      try {
        await fetch('/api/index/rebuild', { method: 'POST' });
        state.page = 1;
        await loadMedia();
      } finally {
        btn.disabled = false;
        btn.textContent = 'Rescan';
      }
    }

    document.getElementById('apply-btn').addEventListener('click', () => {
      state.page = 1;
      loadMedia();
    });

    document.getElementById('reset-btn').addEventListener('click', () => {
      document.getElementById('filter-type').value = '';
      document.getElementById('filter-subtype').value = '';
      document.getElementById('filter-year').value = '';
      document.getElementById('filter-date').value = '';
      document.getElementById('filter-search').value = '';
      document.getElementById('sort-by').value = 'date';
      document.getElementById('sort-order').value = 'desc';
      document.getElementById('view-mode').value = 'grid';
      state.page = 1;
      loadMedia();
    });

    document.getElementById('prev-btn').addEventListener('click', () => {
      if (state.page > 1) {
        state.page -= 1;
        loadMedia();
      }
    });
    document.getElementById('next-btn').addEventListener('click', () => {
      state.page += 1;
      loadMedia();
    });

    document.getElementById('rescan-btn').addEventListener('click', rescan);
    document.getElementById('view-mode').addEventListener('change', loadMedia);

    loadMedia();
  </script>
</body>
</html>`))

var settingsPageTemplate = template.Must(template.New("settings").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>GalleryDuck Settings</title>
  <link rel="icon" type="image/x-icon" href="/favicon.ico">
  <link rel="shortcut icon" type="image/x-icon" href="/favicon.ico">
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
