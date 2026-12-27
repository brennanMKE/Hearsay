package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// fileTypes are the kinds of file the page may have. Anything else in the
// folder, such as Go code, is not given out. The types are here because the
// ones that Go finds differ between computers.
var fileTypes = map[string]string{
	".html":        "text/html; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".json":        "application/json",
	".webmanifest": "application/manifest+json",
	".svg":         "image/svg+xml",
	".png":         "image/png",
	".ico":         "image/x-icon",
	".woff2":       "font/woff2",
	".wav":         "audio/wav",
	".mp3":         "audio/mpeg",
	".m4a":         "audio/mp4",
}

// noVersion is in index.html where the version belongs.
const noVersion = `<meta name="version" content="">`

// versionOf is the same for the same page. It comes from the files that are
// given out and not from the release, so that a change to the server alone does
// not make every phone load the page again.
func versionOf(files fs.FS) (string, error) {
	hash := sha256.New()
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || fileTypes[path.Ext(name)] == "" {
			return err
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		hash.Write([]byte(name + "\x00"))
		hash.Write(sum[:])
		return nil
	})
	return hex.EncodeToString(hash.Sum(nil)[:8]), err
}

// file gives out one file. A folder is its index.html, and is never listed.
func (s *server) file(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		failure(notFound).write(w)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" || strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	if info, err := fs.Stat(s.Files, name); err == nil && info.IsDir() {
		if _, err := fs.Stat(s.Files, name+"/index.html"); err == nil {
			// So that the links in it work. It is relative because a proxy
			// may serve Hearsay in a folder.
			w.Header().Set("Location", "./"+path.Base(name)+"/")
			w.WriteHeader(http.StatusTemporaryRedirect)
			return
		}
	}
	kind := fileTypes[path.Ext(name)]
	data, err := fs.ReadFile(s.Files, name)
	if err != nil || kind == "" || strings.HasPrefix(path.Base(name), ".") {
		failure(notFound).write(w)
		return
	}
	if name == "index.html" {
		data = bytes.Replace(data, []byte(noVersion), []byte(`<meta name="version" content="`+s.version+`">`), 1)
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "no-cache") // a new version shows at once
	// Safari plays a sound only if it can ask for part of it.
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
