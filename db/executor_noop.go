package db

import (
	"context"
)

type (
	NoopExecutor struct{}
)

// Do returns ErrNoopExecutor without running fn.
func (ds NoopExecutor) Do(_ context.Context, _ func(ctx Context) error) error {
	return ErrNoopExecutor
}

func (ds NoopExecutor) RO() ExecutorRO {
	return ds
}

func (ds NoopExecutor) RW() ExecutorRW {
	return ds
}

func (ds NoopExecutor) DoRead(ctx context.Context, fn func(ctx Context) error) error {
	return ds.Do(ctx, fn)
}

func (ds NoopExecutor) DoWrite(ctx context.Context, fn func(ctx Context) error) error {
	return ds.Do(ctx, fn)
}

// DoTx returns ErrNoopExecutor without running fn.
func (ds NoopExecutor) DoTx(_ context.Context, _ func(ctx Context) error) error {
	return ErrNoopExecutor
}

func NewNoopExecutor() NoopExecutor {
	return NoopExecutor{}
}
