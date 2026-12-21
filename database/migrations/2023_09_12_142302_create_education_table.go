package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEducationTable(ctx context.Context) error {
	return schema.Create(ctx, "education", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("subject_id").Nullable().References("subjects").CascadeOnDelete()
		table.String("name")
		table.String("city").Nullable()
		table.String("state").Nullable()
		table.String("major_degree").Nullable()
		table.Boolean("earned_major_degree").Default(false)
		table.String("minor_degree").Nullable()
		table.Boolean("earned_minor_degree").Default(false)
		table.Timestamps()
		table.Date("started_at").Nullable()
		table.Date("ended_at").Nullable()

		table.Index("subject_id")
	})
}
