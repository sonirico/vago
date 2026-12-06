package rp

import "fmt"

// HandlerError is returned by Subscribe when the handler fails on a record. It
// names the record, so the caller can report where the consumer stopped.
type HandlerError struct {
	Topic     string
	Partition int32
	Offset    int64
	Err       error
}

func NewHandlerError(topic string, partition int32, offset int64, err error) *HandlerError {
	return &HandlerError{Topic: topic, Partition: partition, Offset: offset, Err: err}
}

func (e *HandlerError) Error() string {
	return fmt.Sprintf("topic: %s, partition: %d, offset: %d: %v", e.Topic, e.Partition, e.Offset, e.Err)
}

func (e *HandlerError) Unwrap() error {
	return e.Err
}
