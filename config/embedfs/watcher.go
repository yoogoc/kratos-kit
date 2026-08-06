package embedfs

import (
	"context"

	"github.com/go-kratos/kratos/v3/config"
)

var _ config.Watcher = (*watcher)(nil)

// watcher blocks in Next until Stop is called. The contents of an embed.FS are
// fixed at compile time, so there is never a change to report; returning
// immediately instead would spin the watch goroutine in config.Config.
type watcher struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func newWatcher() *watcher {
	ctx, cancel := context.WithCancel(context.Background())
	return &watcher{ctx: ctx, cancel: cancel}
}

// Next blocks until Stop is called and then returns context.Canceled, which
// config.Config treats as the signal to shut the watch goroutine down.
func (w *watcher) Next() ([]*config.KeyValue, error) {
	<-w.ctx.Done()
	return nil, w.ctx.Err()
}

func (w *watcher) Stop() error {
	w.cancel()
	return nil
}
