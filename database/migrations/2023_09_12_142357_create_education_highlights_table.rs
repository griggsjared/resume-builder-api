use laravel::db::Transaction;

pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("education_highlights", |table| {
            table.uuid("id").primary();
            table
                .foreign_uuid("education_id")
                .nullable()
                .references("education")
                .cascade_on_delete();
            table.text("content");
            table.integer("sort").default(9999);
            table.timestamps();

            table.index(["education_id"]);
        })
        .await
}
