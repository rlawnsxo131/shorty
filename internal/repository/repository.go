package repository

import (
	"database/sql"
)

// type QueryOption interface {
// 	apply(*queryOptions)
// }

type QueryOptions struct {
	UseLock bool
	Tx      *sql.Tx
}

// verify-interface-compliance
// @link https://github.com/uber-go/guide/blob/master/style.md#verify-interface-compliance
// var _ QueryOption = (*queryOptionFunc)(nil)

type QueryOptionFn func(*QueryOptions)

func (f QueryOptionFn) apply(o *QueryOptions) {
	f(o)
}

func UseLock() QueryOptionFn {
	return QueryOptionFn(func(o *QueryOptions) {
		o.UseLock = true
	})
}

func UseTx(tx *sql.Tx) QueryOptionFn {
	return QueryOptionFn(func(o *QueryOptions) {
		o.Tx = tx
	})
}

func ApplyOptions(opts []QueryOptionFn) QueryOptions {
	var qOpts QueryOptions

	for _, opt := range opts {
		if opt != nil {
			opt.apply(&qOpts)
		}
	}
	return qOpts
}
