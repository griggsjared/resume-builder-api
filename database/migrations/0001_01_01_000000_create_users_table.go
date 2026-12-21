package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("email").Unique()
		table.Enum("role", "admin", "basic").Default("basic")
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}
