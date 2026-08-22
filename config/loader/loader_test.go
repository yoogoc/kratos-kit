package loader

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

type testConfig struct{ Value string }

func TestLoadPrecedence(t *testing.T) {
	local := t.TempDir()
	if err := os.WriteFile(filepath.Join(local, "config.yaml"), []byte("value: local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var target testConfig
	closeFn, err := Load(&target, Options{
		Defaults:     fstest.MapFS{"default/config.yaml": {Data: []byte("value: default\n")}},
		DefaultRoots: []string{"default"},
		LocalRoots:   []string{local},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()
	if target.Value != "local" {
		t.Fatalf("value = %q", target.Value)
	}
}

func TestMissingOptionalAndExplicit(t *testing.T) {
	var target testConfig
	if closeFn, err := Load(&target, Options{LocalRoots: []string{filepath.Join(t.TempDir(), "missing")}}); err != nil {
		t.Fatal(err)
	} else {
		_ = closeFn()
	}
	if _, err := Load(&target, Options{ExplicitPath: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Fatal("expected explicit path error")
	}
}
