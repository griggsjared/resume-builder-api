package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSkillsTable(ctx context.Context) error {
	return schema.Create(ctx, "skills", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("subject_id").Nullable().References("subjects").CascadeOnDelete()
		table.String("name")
		table.String("category").Nullable()
		table.Integer("sort").Default(9999)
		table.Timestamps()

		table.Index("subject_id")
	})
}
