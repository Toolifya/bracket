package main

import (
	"embed"
	"io/fs"

	"github.com/Toolifya/bracket/http"
)

//go:embed public
var publicFiles embed.FS

// registerAssets mounts the embedded public directory at /assets.
func registerAssets(router *http.Router) {
	sub, err := fs.Sub(publicFiles, "public")
	if err != nil {
		panic(err)
	}
	router.StaticFS("/assets", sub)
}
