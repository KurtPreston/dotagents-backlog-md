package main

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var embeddedWeb embed.FS

// webDistFS returns the embedded web/dist subtree for static serving.
func webDistFS() (fs.FS, error) {
	return fs.Sub(embeddedWeb, "web/dist")
}
