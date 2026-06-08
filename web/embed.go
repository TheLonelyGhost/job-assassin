package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var staticFiles embed.FS

// StaticFS provides access to the embedded static files.
var StaticFS, _ = fs.Sub(staticFiles, "static")
