// Package web holds the files of the page, so that the program is one file.
package web

import "embed"

// Files is this whole folder. The server gives out only the kinds of file that
// a page uses; see internal/server.
//
//go:embed *
var Files embed.FS
