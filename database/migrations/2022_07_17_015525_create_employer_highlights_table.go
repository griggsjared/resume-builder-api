package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployerHighlightsTable(ctx context.Context) error {
	return schema.Create(ctx, "employer_highlights", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("employer_id").Nullable().References("employers").CascadeOnDelete()
		table.Text("content")
		table.Integer("sort").Default(9999)
		table.Timestamps()

		table.Index("employer_id")
	})
}
