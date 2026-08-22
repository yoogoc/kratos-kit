package loader

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/env"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/yoogoc/kratos-kit/config/embedfs"
)

type Options struct {
	Defaults     fs.FS
	DefaultRoots []string
	LocalRoots   []string
	ExplicitPath string
	EnvPrefix    string
}

func Load(target any, opts Options) (func() error, error) {
	var sources []config.Source
	if opts.Defaults != nil {
		for _, root := range opts.DefaultRoots {
			if _, err := fs.Stat(opts.Defaults, root); err == nil {
				sources = append(sources, embedfs.NewFSSource(opts.Defaults, root))
			} else if !os.IsNotExist(err) {
				return nil, fmt.Errorf("stat embedded config %q: %w", root, err)
			}
		}
	}
	for _, root := range opts.LocalRoots {
		if _, err := os.Stat(root); err == nil {
			sources = append(sources, file.NewSource(root))
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("stat local config %q: %w", root, err)
		}
	}
	if opts.ExplicitPath != "" {
		if _, err := os.Stat(opts.ExplicitPath); err != nil {
			return nil, fmt.Errorf("stat explicit config %q: %w", opts.ExplicitPath, err)
		}
		sources = append(sources, file.NewSource(opts.ExplicitPath))
	}
	if opts.EnvPrefix != "" {
		sources = append(sources, env.NewSource(opts.EnvPrefix))
	}
	c := config.New(config.WithSource(sources...))
	if err := c.Load(); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("load config: %w", err)
	}
	if err := c.Scan(target); err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("scan config: %w", err)
	}
	return c.Close, nil
}
