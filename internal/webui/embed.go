// Package webui serves the built-in MyLingoStar PWA shell under /mobile-module/.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed static/*
var embedded embed.FS

const MountPath = "/mobile-module/"

// Files is the embedded mobile-module tree (index.html at the root).
func Files() fs.FS {
	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

// Handler serves the embedded PWA at MountPath.
func Handler() http.Handler {
	return Serve(Files())
}

// Serve serves a MyLingoStar web build under /mobile-module/.
func Serve(files fs.FS) http.Handler {
	fileServer := http.StripPrefix(strings.TrimSuffix(MountPath, "/"), http.FileServerFS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == strings.TrimSuffix(MountPath, "/") {
			http.Redirect(w, r, MountPath, http.StatusMovedPermanently)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), strings.TrimSuffix(MountPath, "/"))
		name = strings.TrimPrefix(name, "/")
		if name == "" || strings.HasSuffix(name, ".html") || name == "sw.js" || name == "manifest.webmanifest" {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		if name == "" || name == "index.html" {
			r = r.Clone(r.Context())
			r.URL.Path, r.URL.RawPath = MountPath, ""
			fileServer.ServeHTTP(w, r)
			return
		}
		if _, err := fs.Stat(files, name); err != nil {
			// Client-side routes inside the module fall back to the shell.
			r = r.Clone(r.Context())
			r.URL.Path, r.URL.RawPath = MountPath, ""
		}
		fileServer.ServeHTTP(w, r)
	})
}

// Owns reports whether the path belongs to the mobile module mount.
func Owns(p string) bool {
	return p == strings.TrimSuffix(MountPath, "/") || strings.HasPrefix(p, MountPath)
}
