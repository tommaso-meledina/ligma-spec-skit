package writeout

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveOutputPathRejectsMissingAndNonDirectoryPath(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := ResolveOutputPath(filepath.Join(tmpDir, "missing"), "MIT")
	if err == nil {
		t.Fatalf("expected error for missing directory")
	}

	filePath := filepath.Join(tmpDir, "not-dir.txt")
	if err := os.WriteFile(filePath, []byte("content"), 0o644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}
	_, err = ResolveOutputPath(filePath, "MIT")
	if err == nil {
		t.Fatalf("expected error for non-directory path")
	}
}

func TestWriteLicenseTextReturnsErrorForMissingDir(t *testing.T) {
	writer := NewFileWriter()
	_, err := writer.WriteLicenseText("/definitely/missing/dir", "MIT", "content")
	if err == nil {
		t.Fatalf("expected write error")
	}
}

func TestWriteLicenseTextReturnsErrorForNonWritableDir(t *testing.T) {
	tmpDir := t.TempDir()
	protectedDir := filepath.Join(tmpDir, "protected")
	if err := os.Mkdir(protectedDir, 0o500); err != nil {
		t.Fatalf("Mkdir error: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(protectedDir, 0o700)
	})

	writer := NewFileWriter()
	_, err := writer.WriteLicenseText(protectedDir, "MIT", "content")
	if err == nil {
		t.Fatalf("expected write error for non-writable directory")
	}
}
