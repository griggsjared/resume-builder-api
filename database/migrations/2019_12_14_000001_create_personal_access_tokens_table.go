package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonalAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.UUIDMorphs("tokenable")
		table.String("name")
		table.String("token").Length(64).Unique()
		table.Text("abilities").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()
	})
}
