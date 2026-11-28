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
		fmt.Fprintln(w, strings.TrimSpace(version))
	})
}
