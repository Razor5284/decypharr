package manager

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirrobot01/decypharr/pkg/arr"
)

func TestProbeOrphanLibraryFile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()

	t.Run("dangling symlink", func(t *testing.T) {
		t.Parallel()
		link := filepath.Join(dir, "dangling.mkv")
		if err := os.Symlink(filepath.Join(dir, "missing-target.mkv"), link); err != nil {
			t.Fatal(err)
		}
		res := probeOrphanLibraryFile(ctx, arr.ContentFile{Path: link, TargetPath: "missing-target.mkv"})
		if !res.broken || res.reason != "library_missing" {
			t.Fatalf("got broken=%v reason=%q", res.broken, res.reason)
		}
	})

	t.Run("empty fuse dir", func(t *testing.T) {
		t.Parallel()
		empty := filepath.Join(dir, "empty-folder")
		if err := os.Mkdir(empty, 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "empty-link")
		if err := os.Symlink(empty, link); err != nil {
			t.Fatal(err)
		}
		res := probeOrphanLibraryFile(ctx, arr.ContentFile{Path: link, TargetPath: "empty-folder"})
		if !res.broken || res.reason != "library_empty_dir" {
			t.Fatalf("got broken=%v reason=%q", res.broken, res.reason)
		}
	})

	t.Run("readable file", func(t *testing.T) {
		t.Parallel()
		target := filepath.Join(dir, "ok.mkv")
		if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "ok-link.mkv")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		res := probeOrphanLibraryFile(ctx, arr.ContentFile{Path: link, TargetPath: "ok.mkv"})
		if !res.healthy || res.broken {
			t.Fatalf("got healthy=%v broken=%v reason=%q", res.healthy, res.broken, res.reason)
		}
	})
}
