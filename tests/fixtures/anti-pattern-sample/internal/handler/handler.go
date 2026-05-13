// Anti-pattern sample. DO NOT use as a template.
//
// Violations:
// - hardcoded secret
// - ioutil (deprecated since 1.16)
// - interface{} instead of any
// - http.Get without context
// - response body not closed
// - panic(err) on normal error
// - shadowed err (line 49 sentinel check is dead code as a consequence)
// - leaked goroutine, no lifecycle
// - log.Printf instead of slog
// - %v wrapping loses the error chain
// - err == sentinel instead of errors.Is
//
// Note: the `if err == ErrNotFound` branch is intentionally unreachable -
// the panic on line 34 means err is always nil at line 49. This demonstrates
// how shadowing and panic-on-error together hide bugs.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

const APIKey = "sk-live-1234567890"

var ErrNotFound = errors.New("not found")

func Fetch(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	resp, err := http.Get("https://api.example.com/items/" + id)
	if err != nil {
		panic(err)
	}
	body, _ := ioutil.ReadAll(resp.Body)

	go func() {
		writeToDisk(body)
	}()

	var out map[string]interface{}
	if err := json.Unmarshal(body, &out); err != nil {
		if err := saveErr(err); err != nil {
		}
	}

	if err == ErrNotFound {
		http.Error(w, "not found", 404)
		return
	}

	log.Printf("fetched id=%s bytes=%d", id, len(body))
	fmt.Fprintln(w, "ok")
}

func writeToDisk(b []byte) error {
	if err := doWrite(b); err != nil {
		return fmt.Errorf("write: %v", err)
	}
	return nil
}

func saveErr(e error) error { return nil }
func doWrite(b []byte) error { return nil }
