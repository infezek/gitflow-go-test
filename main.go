package main

import (
	"fmt"
	"net/http"
	"strings"
)

// Greeting returns the greeting for a name.
func Greeting(name string) string {
	name = strings.TrimSpace(name)
	if r := []rune(name); len(r) > 50 {
		name = string(r[:50])
	}
	if name == "" {
		name = "mundo"
	}
	return fmt.Sprintf("Olá, %s!", name)
}

func main() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, Greeting(r.URL.Query().Get("name")))
	})
	fmt.Println("listening on :8080")
	_ = http.ListenAndServe(":8080", nil)
}
