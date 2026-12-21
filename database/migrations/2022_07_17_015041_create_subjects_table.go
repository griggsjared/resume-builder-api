package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubjectsTable(ctx context.Context) error {
	return schema.Create(ctx, "subjects", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Nullable().References("users").NullOnDelete()
		table.String("first_name")
		table.String("last_name").Nullable()
		table.String("title").Nullable()
		table.String("city").Nullable()
		table.String("state").Nullable()
		table.String("phone_number").Nullable()
		table.String("email").Nullable()
		table.Text("overview").Nullable()
		table.Timestamps()

		table.Index("user_id")
	})
}
