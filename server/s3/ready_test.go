package s3

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
)

func TestReadinessHandlerRejectsUntilStoragesLoad(t *testing.T) {
	orig := conf.StoragesLoaded
	t.Cleanup(func() { conf.StoragesLoaded = orig })

	reached := false
	h := readinessHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	}))

	conf.StoragesLoaded = false
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/mf1/object.txt", strings.NewReader("payload")))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status while loading = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if reached {
		t.Fatal("request reached the S3 handler before storages finished loading")
	}
	if body := rec.Body.String(); !strings.Contains(body, "ServiceUnavailable") {
		t.Fatalf("unexpected error body: %s", body)
	}
	if got := rec.Header().Get("Retry-After"); got != "10" {
		t.Fatalf("Retry-After = %q, want %q", got, "10")
	}

	conf.StoragesLoaded = true
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/mf1/object.txt", strings.NewReader("payload")))

	if !reached {
		t.Fatal("request did not reach the S3 handler after storages loaded")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status after load = %d, want %d", rec.Code, http.StatusOK)
	}
}
