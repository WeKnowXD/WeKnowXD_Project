// Package web embeds static assets and HTML templates into the binary.
package web

import "embed"

// Templates holds the embedded HTML template files.
//go:embed templates
var Templates embed.FS

// Static holds the embedded static asset files.
//go:embed static
var Static embed.FS
