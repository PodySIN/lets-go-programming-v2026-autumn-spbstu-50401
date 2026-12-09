package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
)

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	chans     map[string]chan string
	handlers  []func(ctx context.Context) error
	done      chan struct{}
	closeOnce sync.Once
	stopped   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:  size,
		chans: make(map[string]chan string),
		done:  make(chan struct{}),
	}
}
