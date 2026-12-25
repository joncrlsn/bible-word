package main

import (
	_ "embed"
	"net/http"
)

//go:embed bible-structure.json
var bibleStructureJSON []byte

// ServeBibleStructure serves the embedded Bible book/chapter/verse structure
// used by the reference autocomplete and verse preview. It is static per
// build, so it is safe to cache for a day.
func ServeBibleStructure(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(bibleStructureJSON)
}
