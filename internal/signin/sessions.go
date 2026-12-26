package signin

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Kolonnade/Portiko/rp/session"
	"github.com/Kolonnade/Portiko/rp/session/pgstore"
)

// kept is a store of sign-ins in a database, so that they outlive a restart.
type kept struct {
	*pgstore.Store
	pool *pgxpool.Pool
}

// openKept doesn't connect yet, so a database may start after Hearsay.
func openKept(c *Config) (*kept, error) {
	pool, err := pgxpool.NewWithConfig(context.Background(), c.database)
	if err != nil {
		return nil, err
	}
	store, err := pgstore.New(pgstore.Config{Pool: pool, Key: []byte(c.sessionKey.Reveal())})
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &kept{store, pool}, nil
}

type downKey struct{}

// noticing returns a context in which down becomes true if the sign-ins could
// not be read. Portiko's package takes that for a person who isn't signed in.
func noticing(ctx context.Context) (_ context.Context, down *atomic.Bool) {
	down = &atomic.Bool{}
	return context.WithValue(ctx, downKey{}, down), down
}

func (k *kept) Get(ctx context.Context, id string) (*session.Session, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	s, err := k.Store.Get(ctx, id)
	if err != nil && !errors.Is(err, session.ErrNotFound) {
		if down, ok := ctx.Value(downKey{}).(*atomic.Bool); ok {
			down.Store(true)
		}
	}
	return s, err
}
