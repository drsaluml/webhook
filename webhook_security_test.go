package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/adnanh/webhook/internal/hook"
	"github.com/gorilla/mux"
)

func TestMaxRequestBody(t *testing.T) {
	log.SetOutput(io.Discard)

	oldLimit := *maxRequestBody
	*maxRequestBody = 16
	defer func() { *maxRequestBody = oldLimit }()

	hooksMu.Lock()
	loadedHooksFromFiles["limit-test"] = hook.Hooks{{ID: "limit", ResponseMessage: "ok"}}
	hooksMu.Unlock()
	defer func() {
		hooksMu.Lock()
		delete(loadedHooksFromFiles, "limit-test")
		hooksMu.Unlock()
	}()

	for _, tt := range []struct {
		name        string
		body        string
		contentType string
		want        int
	}{
		{"exact limit", `{"a":"12345678"}`, "application/json", http.StatusOK},
		{"small json", `{"a":1}`, "application/json", http.StatusOK},
		{"large json", `{"a":"` + strings.Repeat("x", 64) + `"}`, "application/json", http.StatusRequestEntityTooLarge},
		{"large multipart", "--b\r\nContent-Disposition: form-data; name=\"a\"\r\n\r\n" + strings.Repeat("x", 64) + "\r\n--b--\r\n", "multipart/form-data; boundary=b", http.StatusRequestEntityTooLarge},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/hooks/limit", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			// Hide the length so the streaming limit is exercised, not
			// only the Content-Length check.
			req.ContentLength = -1
			req = mux.SetURLVars(req, map[string]string{"id": "limit"})
			rec := httptest.NewRecorder()

			hookHandler(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d (body %q)", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

// TestConcurrentHookReload exercises hook lookups while hooks are being
// reloaded and removed; run with -race to detect unsynchronised access.
func TestConcurrentHookReload(t *testing.T) {
	log.SetOutput(io.Discard)

	oldNoPanic := *noPanic
	*noPanic = true
	defer func() { *noPanic = oldNoPanic }()

	const path = "race-test"
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			hooksMu.Lock()
			loadedHooksFromFiles[path] = hook.Hooks{{ID: "race"}}
			hooksMu.Unlock()
			removeHooks(path)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			matchLoadedHook("race")
			lenLoadedHooks()
		}
	}()
	wg.Wait()
}
