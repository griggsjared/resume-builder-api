package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployersTable(ctx context.Context) error {
	return schema.Create(ctx, "employers", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("subject_id").Nullable().References("subjects").CascadeOnDelete()
		table.String("name")
		table.String("city").Nullable()
		table.String("state").Nullable()
		table.Timestamps()
		table.Date("started_at").Nullable()
		table.Date("ended_at").Nullable()

		table.Index("subject_id")
	})
}
