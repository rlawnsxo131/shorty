package repository

import (
	"database/sql"
)

// type QueryOption interface {
// 	apply(*queryOptions)
// }

type queryOptions struct {
	WithLock bool
	Tx       *sql.Tx
}

// verify-interface-compliance
// @link https://github.com/uber-go/guide/blob/master/style.md#verify-interface-compliance
// var _ QueryOption = (*queryOptionFunc)(nil)

type QueryOptionFn func(*queryOptions)

func (f QueryOptionFn) apply(o *queryOptions) {
	f(o)
}

func WithLock() QueryOptionFn {
	return QueryOptionFn(func(o *queryOptions) {
		o.WithLock = true
	})
}

func WithTx(tx *sql.Tx) QueryOptionFn {
	return QueryOptionFn(func(o *queryOptions) {
		o.Tx = tx
	})
}

func applyOptions(opts []QueryOptionFn) queryOptions {
	var qOpts queryOptions

	for _, opt := range opts {
		if opt != nil {
			opt.apply(&qOpts)
		}
	}
	return qOpts
}
