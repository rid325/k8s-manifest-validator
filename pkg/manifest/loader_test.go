package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindYAMLFiles(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "apps")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"a.yaml", "apps/b.yml", "README.md"} {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte("kind: ConfigMap\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := FindYAMLFiles(dir)
	if err != nil {
		t.Fatalf("FindYAMLFiles error: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("got %d yaml files (%v), want 2", len(files), files)
	}
}
