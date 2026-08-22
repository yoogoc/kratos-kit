package tx

import "context"

type Runner interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}
type RunnerFunc func(context.Context, func(context.Context) error) error

func (fn RunnerFunc) WithinTransaction(ctx context.Context, callback func(context.Context) error) error {
	return fn(ctx, callback)
}
