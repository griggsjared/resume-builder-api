package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEducationHighlightsTable(ctx context.Context) error {
	return schema.Create(ctx, "education_highlights", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("education_id").Nullable().References("education").CascadeOnDelete()
		table.Text("content")
		table.Integer("sort").Default(9999)
		table.Timestamps()

		table.Index("education_id")
	})
}
