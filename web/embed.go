// Package web holds the browser frontend (HTML/CSS/JS).
// The files are embedded into the Go binary, so the server works
// no matter which directory it is started from.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var files embed.FS

var (
	// IndexHTML is the main page, served at "/".
	IndexHTML = mustRead("static/index.html")
	// NotFoundHTML is shown when a short link does not exist or has expired.
	NotFoundHTML = mustRead("static/404.html")
)

// StaticFS exposes the files under static/ (CSS, JS) for serving at /static/.
func StaticFS() http.FileSystem {
	sub, err := fs.Sub(files, "static")
	if err != nil {
		panic(err)
	}
	return http.FS(sub)
}

func mustRead(name string) []byte {
	b, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return b
}
