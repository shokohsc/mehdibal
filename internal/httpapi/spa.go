package httpapi

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

// spaHandler serves the built Vue application and falls back to index.html for
// client-side routes. Missing builds return an actionable message.
func spaHandler(webDir string) http.Handler {
	root := os.DirFS(webDir)
	files := http.FileServerFS(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not_found", "Cette route API n'existe pas.")
			return
		}

		if _, err := fs.Stat(root, "index.html"); err != nil {
			http.Error(w,
				"Frontend not built. Run `npm install && npm run build` in web/, or use `npm run dev` with the Vite dev server.",
				http.StatusServiceUnavailable,
			)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if info, err := fs.Stat(root, name); err == nil && !info.IsDir() {
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}

		// Missing static assets must not fall back to index.html: a 200 HTML
		// response for a .js/.css request only produces confusing MIME errors.
		if strings.HasPrefix(name, "assets/") || path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Cache-Control", "no-cache")
		fallback := r.Clone(r.Context())
		fallback.URL.Path = "/"
		fallback.URL.RawPath = ""
		files.ServeHTTP(w, fallback)
	})
}
