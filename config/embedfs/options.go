package embedfs

import "io/fs"

type options struct {
	format    string
	recursive bool
	filter    func(path string, d fs.DirEntry) bool
}

// Option is an embed source option.
type Option func(*options)

func newOptions(opts ...Option) options {
	o := options{recursive: true}
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// WithFormat forces the format of every loaded file, e.g. "yaml" or "json".
// By default the format is derived from the file extension, which leaves it
// empty for extensionless files and makes kratos fall back to expanding the
// key into a nested map instead of decoding the value.
func WithFormat(format string) Option {
	return func(o *options) { o.format = format }
}

// WithRecursive sets whether sub directories of the root are walked. It is
// true by default, since go:embed of a directory embeds its whole tree.
// Setting it to false matches config/file, which only loads the top level.
func WithRecursive(recursive bool) Option {
	return func(o *options) { o.recursive = recursive }
}

// WithFilter keeps only the entries fn returns true for. path is the full
// slash separated path inside the filesystem. Rejecting a directory skips its
// whole subtree. Files and directories whose name starts with "." or "_" are
// always skipped and never reach fn.
func WithFilter(fn func(path string, d fs.DirEntry) bool) Option {
	return func(o *options) { o.filter = fn }
}
