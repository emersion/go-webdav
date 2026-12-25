package webdav

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emersion/go-webdav/internal"
)

func TestLocalFileSystemCopyDirectory(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{"src/a.txt": "a", "src/sub/b.txt": "b", "dst/old.txt": "old"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fs := LocalFileSystem(dir)
	if _, err := fs.Copy(context.Background(), "/src", "/dst", &CopyOptions{}); err != nil {
		t.Fatalf("Copy() = %v", err)
	}

	for name, want := range map[string]string{"dst/a.txt": "a", "dst/sub/b.txt": "b"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "dst/old.txt")); !os.IsNotExist(err) {
		t.Errorf("dst/old.txt still exists after overwrite: %v", err)
	}
}

func TestLocalFileSystemMoveMissingSource(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "report.txt")
	if err := os.WriteFile(dst, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}

	fs := LocalFileSystem(dir)
	if _, err := fs.Move(context.Background(), "/draft.txt", "/report.txt", &MoveOptions{}); err == nil {
		t.Fatal("Move() of a missing source succeeded")
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != "v1" {
		t.Errorf("report.txt = %q, %v; want %q", got, err, "v1")
	}
}

func TestLocalFileSystemMissingParentConflict(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}

	fs := LocalFileSystem(dir)
	ctx := context.Background()

	tests := []struct {
		name string
		op   func() error
	}{
		{"Create", func() error {
			_, _, err := fs.Create(ctx, "/missing/b.txt", io.NopCloser(strings.NewReader("b")), &CreateOptions{})
			return err
		}},
		{"CopyFile", func() error {
			_, err := fs.Copy(ctx, "/a.txt", "/missing/b.txt", &CopyOptions{})
			return err
		}},
		{"CopyDirectory", func() error {
			_, err := fs.Copy(ctx, "/d", "/missing/d", &CopyOptions{})
			return err
		}},
		{"Move", func() error {
			_, err := fs.Move(ctx, "/a.txt", "/missing/b.txt", &MoveOptions{})
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.op()
			var httpErr *internal.HTTPError
			// RFC 4918 sections 9.7.1, 9.8.5 and 9.9.4: a missing parent of
			// the destination is a conflict, not a missing resource.
			if !errors.As(err, &httpErr) || httpErr.Code != http.StatusConflict {
				t.Errorf("got %v, want HTTP %v", err, http.StatusConflict)
			}
		})
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("connection dropped") }
func (failingReader) Close() error             { return nil }

func TestLocalFileSystemCreateInterruptedOverwrite(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "report.txt")
	if err := os.WriteFile(p, []byte("v1"), 0o640); err != nil {
		t.Fatal(err)
	}

	fs := LocalFileSystem(dir)
	if _, _, err := fs.Create(context.Background(), "/report.txt", failingReader{}, &CreateOptions{}); err == nil {
		t.Fatal("Create() with a failing body succeeded")
	}
	got, err := os.ReadFile(p)
	if err != nil || string(got) != "v1" {
		t.Errorf("report.txt = %q, %v; want %q", got, err, "v1")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory has %d entries, want only report.txt", len(entries))
	}

	if _, created, err := fs.Create(context.Background(), "/report.txt", io.NopCloser(strings.NewReader("v2")), &CreateOptions{}); err != nil || created {
		t.Fatalf("Create() overwrite = created %v, %v", created, err)
	}
	got, err = os.ReadFile(p)
	if err != nil || string(got) != "v2" {
		t.Errorf("report.txt = %q, %v; want %q", got, err, "v2")
	}
	if info, err := os.Stat(p); err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("report.txt permissions = %v, %v; want 0640", info.Mode().Perm(), err)
	}
}
