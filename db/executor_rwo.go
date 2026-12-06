package db

import (
	"context"
)

type (
	dbExecutorRWO struct {
		ro Handler
		rw Handler
	}

	ExecutorRWO interface {
		RO() ExecutorRO
		RW() ExecutorRW

		DoRead(ctx context.Context, fn func(ctx Context) error) error
		DoWrite(ctx context.Context, fn func(ctx Context) error) error
		DoTx(ctx context.Context, fn func(ctx Context) error) error
	}
)

func (ds *dbExecutorRWO) RO() ExecutorRO {
	return newExecutor(ds.ro)
}

func (ds *dbExecutorRWO) RW() ExecutorRW {
	return newExecutor(ds.rw)
}

func (ds *dbExecutorRWO) DoRead(ctx context.Context, fn func(ctx Context) error) error {
	return newExecutor(ds.ro).Do(ctx, fn)
}

func (ds *dbExecutorRWO) DoWrite(ctx context.Context, fn func(ctx Context) error) error {
	return newExecutor(ds.rw).Do(ctx, fn)
}

func (ds *dbExecutorRWO) DoTx(ctx context.Context, fn func(ctx Context) error) error {
	return newExecutor(ds.rw).DoTx(ctx, fn)
}

func NewRWOExecutor(ro, rw Handler) ExecutorRWO {
	return &dbExecutorRWO{
		ro: ro,
		rw: rw,
	}
}
