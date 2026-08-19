package charging

import (
	"errors"
	"sync/atomic"
)

var taskOpen int32
var ErrTaskResource = errors.New("task resource exhausted")

type TaskResource struct{ closed bool }

func OpenTaskResource() (*TaskResource, error) {
	if atomic.AddInt32(&taskOpen, 1) > 3 {
		atomic.AddInt32(&taskOpen, -1)
		return nil, ErrTaskResource
	}
	return &TaskResource{}, nil
}
func (r *TaskResource) Close() {
	if r != nil && !r.closed {
		r.closed = true
		atomic.AddInt32(&taskOpen, -1)
	}
}
func WithTaskResource(fn func() error) error {
	r, err := OpenTaskResource()
	if err != nil {
		return err
	}
	defer r.Close()
	return fn()
}
func ResetTaskResources() { atomic.StoreInt32(&taskOpen, 0) }
