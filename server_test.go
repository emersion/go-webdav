package webdav

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHandlerCopyMoveOntoItself(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(&Handler{FileSystem: LocalFileSystem(dir)})
	defer ts.Close()

	for _, method := range []string{"COPY", "MOVE"} {
		req, err := http.NewRequest(method, ts.URL+"/a.txt", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Destination", ts.URL+"/a.txt")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%v onto itself: status = %v, want %v", method, resp.StatusCode, http.StatusForbidden)
		}
	}

	if got, err := os.ReadFile(p); err != nil || string(got) != "a" {
		t.Errorf("a.txt = %q, %v; want %q", got, err, "a")
	}
}

func TestHandlerCopyMoveInvalidHeaders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(&Handler{FileSystem: LocalFileSystem(dir)})
	defer ts.Close()

	for _, method := range []string{"COPY", "MOVE"} {
		for _, h := range []struct{ name, value string }{
			{"Overwrite", "maybe"},
			{"Depth", "2"},
		} {
			req, err := http.NewRequest(method, ts.URL+"/a.txt", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Destination", ts.URL+"/b.txt")
			req.Header.Set(h.name, h.value)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("%v with invalid %v header: status = %v, want %v", method, h.name, resp.StatusCode, http.StatusBadRequest)
			}
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err != nil {
		t.Errorf("a.txt should be untouched: %v", err)
	}
}
