package app

import (
	"io/fs"
	"net/http"
	"slices"
	"strings"
)

var pagePaths = []string{"/links", "/privacy", "/terms", "/abuse"}

func Site(root fs.FS) http.Handler {
	files := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/manage/"):
			r.URL.Path = "/"
		case slices.Contains(pagePaths, r.URL.Path):
			r.URL.Path = "/"
		case r.URL.Path == "/", strings.HasPrefix(r.URL.Path, "/assets/") && !strings.HasSuffix(r.URL.Path, "/"):
		default:
			writeError(w, r, http.StatusNotFound)
			return
		}
		files.ServeHTTP(w, r)
	})
}
