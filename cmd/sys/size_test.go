//go:build !windows

package sys

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectorySizes_SkipsSymlinks(t *testing.T) {
	outside := t.TempDir()
	writeSizedFile(t, filepath.Join(outside, "huge.bin"), 64*1024)

	root := t.TempDir()
	realDir := filepath.Join(root, "real")
	writeSizedFile(t, filepath.Join(realDir, "small.txt"), 1024)

	// Top-level symlink to directory outside root
	if err := os.Symlink(outside, filepath.Join(root, "link-outside")); err != nil {
		t.Fatalf("symlink top-level: %v", err)
	}
	// Nested symlink inside real dir
	if err := os.Symlink(outside, filepath.Join(realDir, "nested-link")); err != nil {
		t.Fatalf("symlink nested: %v", err)
	}

	res, err := scanDirectorySizes(root, 4)
	if err != nil {
		t.Fatalf("scanDirectorySizes: %v", err)
	}

	if res.skippedSymlinks != 2 {
		t.Errorf("skippedSymlinks = %d, want 2", res.skippedSymlinks)
	}
	if res.totalFiles != 1 {
		t.Errorf("totalFiles = %d, want 1", res.totalFiles)
	}

	var foundLink bool
	for _, item := range res.items {
		if item.name == "link-outside" {
			foundLink = true
			if !item.isSymlink || item.size != 0 || item.isDir {
				t.Errorf("unexpected link entry: %+v", item)
			}
		}
		if item.name == "real" && item.size >= 64*1024 {
			t.Errorf("real dir unexpectedly followed nested symlink, size = %d", item.size)
		}
	}
	if !foundLink {
		t.Errorf("expected link-outside entry in results: %+v", res.items)
	}
}

func TestScanDirectorySizes_SparseFileUsesAllocatedBlocks(t *testing.T) {
	root := t.TempDir()
	sparsePath := filepath.Join(root, "disk.raw")
	f, err := os.Create(sparsePath)
	if err != nil {
		t.Fatalf("create sparse file: %v", err)
	}
	// 1 GiB apparent size, 0 bytes actually allocated
	if err := f.Truncate(1 << 30); err != nil {
		f.Close()
		t.Fatalf("truncate sparse file: %v", err)
	}
	f.Close()

	res, err := scanDirectorySizes(root, 4)
	if err != nil {
		t.Fatalf("scanDirectorySizes: %v", err)
	}

	// Allocated disk usage must be dramatically smaller than 1 GiB apparent size
	if res.totalSize >= 1024*1024 {
		t.Errorf("expected sparse file allocated size < 1 MiB, got %d bytes", res.totalSize)
	}
	if got := calcDirSize(root); got >= 1024*1024 {
		t.Errorf("calcDirSize sparse file = %d bytes, expected < 1 MiB", got)
	}
}

func TestScanDirectorySizes_DeduplicatesHardlinks(t *testing.T) {
	root := t.TempDir()
	dirA := filepath.Join(root, "a")
	dirB := filepath.Join(root, "b")
	if err := os.MkdirAll(dirA, 0o755); err != nil {
		t.Fatalf("mkdir a: %v", err)
	}
	if err := os.MkdirAll(dirB, 0o755); err != nil {
		t.Fatalf("mkdir b: %v", err)
	}

	orig := filepath.Join(dirA, "shared.bin")
	writeSizedFile(t, orig, 32*1024)
	if err := os.Link(orig, filepath.Join(dirB, "shared-link.bin")); err != nil {
		t.Fatalf("hardlink: %v", err)
	}

	info, err := os.Stat(orig)
	if err != nil {
		t.Fatalf("stat orig: %v", err)
	}
	wantBytes, _, _ := actualFileDiskUsage(info)

	res, err := scanDirectorySizes(root, 4)
	if err != nil {
		t.Fatalf("scanDirectorySizes: %v", err)
	}

	if res.dedupedHardlinks != 1 {
		t.Errorf("dedupedHardlinks = %d, want 1", res.dedupedHardlinks)
	}
	if res.totalSize != wantBytes {
		t.Errorf("totalSize = %d, want %d (single inode)", res.totalSize, wantBytes)
	}
	if got := calcDirSize(root); got != wantBytes {
		t.Errorf("calcDirSize = %d, want %d (single inode)", got, wantBytes)
	}
}
