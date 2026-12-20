// Package web embeds the HTML template and browser assets for nplot.
package web

import "embed"

//go:embed index.html static
var Files embed.FS
