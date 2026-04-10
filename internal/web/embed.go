// Package web embeds the static frontend assets.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:assets
var files embed.FS

// FS returns a filesystem rooted at "assets/" with the embedded files.
func FS() fs.FS {
	sub, err := fs.Sub(files, "assets")
	if err != nil {
		panic(err) // impossible: "assets" is a compile-time constant
	}
	return sub
}
