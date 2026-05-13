// Package web exposes embedded static assets and HTML templates.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var staticFS embed.FS

//go:embed template/index.html.tmpl
var IndexTemplate string

// Static returns a filesystem rooted at the static/ directory.
func Static() fs.FS {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	return sub
}
