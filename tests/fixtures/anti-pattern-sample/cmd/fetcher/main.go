// Anti-pattern sample. DO NOT use as a template.
//
// Violations:
// - http.HandleFunc on the default mux (no own mux, no ReadHeaderTimeout)
// - log.Println / log.Fatal (skips defers)
// - http.ListenAndServe error discarded
// - no graceful shutdown
// - no context plumbing
package main

import (
	"log"
	"net/http"

	"example.com/anti/internal/handler"
)

func main() {
	http.HandleFunc("/fetch/", handler.Fetch)
	log.Println("listening on :8080")
	http.ListenAndServe(":8080", nil)
}
