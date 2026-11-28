package main

import (
	_ "embed"
	"fmt"
	"net/http"
	"strings"
)

//go:embed VERSION
var version string

func init() {
	http.HandleFunc("/version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintln(w, strings.TrimSpace(version))
	})
}
