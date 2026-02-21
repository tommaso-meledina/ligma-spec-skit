package writeout

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveOutputPathDefaultAndExplicitDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd error: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWD)
	})
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir error: %v", err)
	}

	defaultPath, err := ResolveOutputPath("", "MIT")
	if err != nil {
		t.Fatalf("ResolveOutputPath default error: %v", err)
	}
	if filepath.Base(defaultPath) != "MIT.txt" || filepath.Dir(defaultPath) == "" {
		t.Fatalf("unexpected default output path: %q", defaultPath)
	}

	explicitDir := filepath.Join(tmpDir, "out")
	if err := os.Mkdir(explicitDir, 0o755); err != nil {
		t.Fatalf("Mkdir error: %v", err)
	}
	explicitPath, err := ResolveOutputPath(explicitDir, "Apache-2.0")
	if err != nil {
		t.Fatalf("ResolveOutputPath explicit error: %v", err)
	}
	if explicitPath != filepath.Join(explicitDir, "Apache-2.0.txt") {
		t.Fatalf("unexpected explicit output path: %q", explicitPath)
	}
}

func TestWriteLicenseTextOverwritesDeterministically(t *testing.T) {
	tmpDir := t.TempDir()
	writer := NewFileWriter()

	out, err := writer.WriteLicenseText(tmpDir, "MIT", "v1")
	if err != nil {
		t.Fatalf("write #1 error: %v", err)
	}
	out, err = writer.WriteLicenseText(tmpDir, "MIT", "v2")
	if err != nil {
		t.Fatalf("write #2 error: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if string(raw) != "v2" {
		t.Fatalf("unexpected file content %q", string(raw))
	}
}
