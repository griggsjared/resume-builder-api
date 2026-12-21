package commands

import (
	"context"

	"go.laravel.com/console"

	"app/services"
)

// PruneExpiredTokens deletes expired access tokens.
type PruneExpiredTokens struct{}

func (*PruneExpiredTokens) Name() string        { return "tokens:prune-expired" }
func (*PruneExpiredTokens) Description() string { return "Delete expired access tokens" }

func (*PruneExpiredTokens) Run(ctx context.Context, c *console.Console) error {
	deleted, err := services.From(ctx).AccessTokens.PruneExpired(ctx)
	if err != nil {
		return err
	}

	c.Linef("Pruned %d expired access tokens.", deleted)

	return nil
}
