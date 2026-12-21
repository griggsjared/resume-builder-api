package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubjectHighlightsTable(ctx context.Context) error {
	return schema.Create(ctx, "subject_highlights", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("subject_id").Nullable().References("subjects").CascadeOnDelete()
		table.Text("content")
		table.Integer("sort").Default(9999)
		table.Timestamps()

		table.Index("subject_id")
	})
}
