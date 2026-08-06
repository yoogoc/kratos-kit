// Package embedfs implements a kratos config.Source backed by an embed.FS,
// so configuration files compiled into the binary are loaded the same way
// on-disk ones are by config/file.
package embedfs

import (
	"embed"
	"io/fs"
	"path"
	"strings"

	"github.com/go-kratos/kratos/v3/config"
)

var _ config.Source = (*source)(nil)

type source struct {
	fsys fs.FS
	root string
	opts options
}

// NewSource new an embed.FS source. root is the file or directory to load,
// relative to the root of the embedded filesystem; use "." to load everything
// that was embedded.
//
//	//go:embed configs
//	var configFS embed.FS
//
//	c := config.New(config.WithSource(embedfs.NewSource(configFS, "configs")))
func NewSource(fsys embed.FS, root string, opts ...Option) config.Source {
	return NewFSSource(fsys, root, opts...)
}

// NewFSSource is NewSource for an arbitrary fs.FS. It accepts the result of
// fs.Sub on an embed.FS, os.DirFS, fstest.MapFS, and anything else that only
// needs to be read at Load time.
func NewFSSource(fsys fs.FS, root string, opts ...Option) config.Source {
	return &source{fsys: fsys, root: cleanPath(root), opts: newOptions(opts...)}
}

func (s *source) Load() ([]*config.KeyValue, error) {
	fi, err := fs.Stat(s.fsys, s.root)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		kv, err := s.loadFile(s.root)
		if err != nil {
			return nil, err
		}
		return []*config.KeyValue{kv}, nil
	}
	return s.loadDir()
}

// Watch returns a watcher that never reports a change: an embed.FS is baked
// into the binary at compile time and cannot change while the process runs.
func (s *source) Watch() (config.Watcher, error) {
	return newWatcher(), nil
}

// loadDir walks the root directory. fs.WalkDir visits entries in lexical
// order, so the merge order of the returned key values is deterministic.
func (s *source) loadDir() (kvs []*config.KeyValue, err error) {
	err = fs.WalkDir(s.fsys, s.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// The root itself is always walked, even when it is hidden or
			// the caller's filter would reject it.
			if p == s.root {
				return nil
			}
			if !s.opts.recursive || s.skip(p, d) {
				return fs.SkipDir
			}
			return nil
		}
		if s.skip(p, d) {
			return nil
		}
		kv, err := s.loadFile(p)
		if err != nil {
			return err
		}
		kvs = append(kvs, kv)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return kvs, nil
}

func (s *source) loadFile(p string) (*config.KeyValue, error) {
	data, err := fs.ReadFile(s.fsys, p)
	if err != nil {
		return nil, err
	}
	return &config.KeyValue{
		Key:    s.key(p),
		Value:  data,
		Format: s.format(p),
	}, nil
}

// key is the path relative to the root directory, so that files with the same
// base name in different sub directories do not collide.
func (s *source) key(p string) string {
	if s.root == "." {
		return p
	}
	if rel := strings.TrimPrefix(p, s.root+"/"); rel != p {
		return rel
	}
	return path.Base(p)
}

func (s *source) format(p string) string {
	if s.opts.format != "" {
		return s.opts.format
	}
	return format(path.Base(p))
}

func (s *source) skip(p string, d fs.DirEntry) bool {
	if isHidden(d.Name()) {
		return true
	}
	if s.opts.filter != nil && !s.opts.filter(p, d) {
		return true
	}
	return false
}

// format reports the config format of a file, taken from its extension, and
// matches the behaviour of config/file: "app.yaml" is "yaml", "app" is "".
func format(name string) string {
	if i := strings.LastIndex(name, "."); i > 0 {
		return name[i+1:]
	}
	return ""
}

// isHidden reports the dot and underscore prefixes that go:embed itself skips
// unless the pattern uses the "all:" prefix.
func isHidden(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// cleanPath normalises root into a path fs.FS accepts: slash separated,
// unrooted, and "." for the whole filesystem.
func cleanPath(root string) string {
	root = path.Clean("/" + strings.TrimSpace(root))
	if root == "/" {
		return "."
	}
	return root[1:]
}
