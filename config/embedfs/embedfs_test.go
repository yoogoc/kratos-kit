package embedfs

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-kratos/kratos/v3/config"
)

// "all:" keeps the .hidden directory in the filesystem, so the tests below
// exercise the source's own hidden filtering rather than go:embed's.
//
//go:embed all:testdata/configs
var configFS embed.FS

func keys(kvs []*config.KeyValue) []string {
	ks := make([]string, 0, len(kvs))
	for _, kv := range kvs {
		ks = append(ks, kv.Key)
	}
	return ks
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestLoadDir(t *testing.T) {
	kvs, err := NewSource(configFS, "testdata/configs").Load()
	if err != nil {
		t.Fatal(err)
	}
	// Lexical order, hidden directory dropped, sub directory kept.
	want := []string{"README.md", "app.yaml", "database/app.yaml", "server.json"}
	if got := keys(kvs); !equal(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	for _, kv := range kvs {
		if len(kv.Value) == 0 {
			t.Errorf("%s: empty value", kv.Key)
		}
	}
	if got, want := kvs[1].Format, "yaml"; got != want {
		t.Errorf("format = %q, want %q", got, want)
	}
	if got, want := kvs[3].Format, "json"; got != want {
		t.Errorf("format = %q, want %q", got, want)
	}
}

func TestLoadFile(t *testing.T) {
	kvs, err := NewSource(configFS, "testdata/configs/app.yaml").Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(kvs) != 1 {
		t.Fatalf("len(kvs) = %d, want 1", len(kvs))
	}
	if got, want := kvs[0].Key, "app.yaml"; got != want {
		t.Errorf("key = %q, want %q", got, want)
	}
	if got, want := kvs[0].Format, "yaml"; got != want {
		t.Errorf("format = %q, want %q", got, want)
	}
}

func TestLoadRoot(t *testing.T) {
	kvs, err := NewSource(configFS, ".").Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"testdata/configs/README.md",
		"testdata/configs/app.yaml",
		"testdata/configs/database/app.yaml",
		"testdata/configs/server.json",
	}
	if got := keys(kvs); !equal(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
}

func TestNotExist(t *testing.T) {
	if _, err := NewSource(configFS, "testdata/nope").Load(); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestOptions(t *testing.T) {
	t.Run("not recursive", func(t *testing.T) {
		kvs, err := NewSource(configFS, "testdata/configs", WithRecursive(false)).Load()
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"README.md", "app.yaml", "server.json"}
		if got := keys(kvs); !equal(got, want) {
			t.Fatalf("keys = %v, want %v", got, want)
		}
	})

	t.Run("filter", func(t *testing.T) {
		onlyYAML := WithFilter(func(_ string, d fs.DirEntry) bool {
			return d.IsDir() || format(d.Name()) == "yaml"
		})
		kvs, err := NewSource(configFS, "testdata/configs", onlyYAML).Load()
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"app.yaml", "database/app.yaml"}
		if got := keys(kvs); !equal(got, want) {
			t.Fatalf("keys = %v, want %v", got, want)
		}
	})

	t.Run("filter skips subtree", func(t *testing.T) {
		noDatabase := WithFilter(func(p string, _ fs.DirEntry) bool {
			return p != "testdata/configs/database"
		})
		kvs, err := NewSource(configFS, "testdata/configs", noDatabase).Load()
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"README.md", "app.yaml", "server.json"}
		if got := keys(kvs); !equal(got, want) {
			t.Fatalf("keys = %v, want %v", got, want)
		}
	})

	t.Run("format", func(t *testing.T) {
		kvs, err := NewSource(configFS, "testdata/configs/app.yaml", WithFormat("yml")).Load()
		if err != nil {
			t.Fatal(err)
		}
		if got, want := kvs[0].Format, "yml"; got != want {
			t.Errorf("format = %q, want %q", got, want)
		}
	})
}

func TestFSSource(t *testing.T) {
	sub, err := fs.Sub(configFS, "testdata/configs")
	if err != nil {
		t.Fatal(err)
	}
	kvs, err := NewFSSource(sub, "database").Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"app.yaml"}
	if got := keys(kvs); !equal(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}

	kvs, err = NewFSSource(fstest.MapFS{
		"a/b.json": &fstest.MapFile{Data: []byte(`{"a":1}`)},
	}, "/").Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := keys(kvs); !equal(got, []string{"a/b.json"}) {
		t.Fatalf("keys = %v, want [a/b.json]", got)
	}
}

func TestWatcher(t *testing.T) {
	w, err := NewSource(configFS, "testdata/configs").Watch()
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := w.Next()
		done <- err
	}()

	select {
	case err := <-done:
		t.Fatalf("Next returned before Stop: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	if err := w.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Next did not return after Stop")
	}
}

// TestConfig checks the source through kratos config: the values decode and
// the sub directory file merges on top of the top level one.
func TestConfig(t *testing.T) {
	c := config.New(config.WithSource(NewSource(configFS, "testdata/configs",
		WithFilter(func(_ string, d fs.DirEntry) bool {
			return d.IsDir() || format(d.Name()) != "md"
		}),
	)))
	defer c.Close()

	if err := c.Load(); err != nil {
		t.Fatal(err)
	}

	var conf struct {
		Service struct {
			Name string `json:"name"`
		} `json:"service"`
		Server struct {
			HTTP struct {
				Addr string `json:"addr"`
			} `json:"http"`
		} `json:"server"`
		Data struct {
			Database struct {
				Driver string `json:"driver"`
			} `json:"database"`
		} `json:"data"`
	}
	if err := c.Scan(&conf); err != nil {
		t.Fatal(err)
	}
	if got, want := conf.Service.Name, "kratos-kit"; got != want {
		t.Errorf("service.name = %q, want %q", got, want)
	}
	if got, want := conf.Server.HTTP.Addr, "0.0.0.0:8000"; got != want {
		t.Errorf("server.http.addr = %q, want %q", got, want)
	}
	if got, want := conf.Data.Database.Driver, "mysql"; got != want {
		t.Errorf("data.database.driver = %q, want %q", got, want)
	}
}
