package compute

import (
	"context"
	"time"
)

// WaitOperation polls an operation until it is terminal, every half second
// at first and growing to every five; each answer goes to seen when it is
// set. The caller's context bounds the wait. A failed operation is answered,
// not an error: the caller reads its state and reason.
func (c *Client) WaitOperation(ctx context.Context, id string, seen func(*Operation)) (*Operation, error) {
	every := 500 * time.Millisecond
	for {
		op, err := c.GetOperation(ctx, id)
		if err != nil {
			return nil, err
		}
		if seen != nil {
			seen(op)
		}
		if op.Terminal {
			return op, nil
		}
		if err := sleep(ctx, every); err != nil {
			return op, err
		}
		every = min(5*time.Second, every*3/2)
	}
}
