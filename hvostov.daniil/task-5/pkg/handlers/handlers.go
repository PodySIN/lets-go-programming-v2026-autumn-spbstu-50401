package handlers

import (
	"errors"
)

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var (
	ErrCannotBeDecorated = errors.New("can't be decorated")
	ErrNoInputChans      = errors.New("no input channels")
	ErrNoOutputChans     = errors.New("no output channels")
)
