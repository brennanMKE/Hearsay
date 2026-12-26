package translate

import (
	"context"
	"errors"
	"net"
)

// ErrDown means that no answer came: the server is off, unreachable or slow.
var ErrDown = errors.New("the translation server did not answer")

// unanswered replaces Go's own error, which can hold the server's address.
func unanswered(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if timeout, ok := errors.AsType[net.Error](err); ok && timeout.Timeout() {
		return errors.Join(ErrDown, errors.New("it took too long"))
	}
	return ErrDown
}
