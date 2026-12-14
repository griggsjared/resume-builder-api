use laravel::db::Transaction;

pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("employer_highlights", |table| {
            table.uuid("id").primary();
            table
                .foreign_uuid("employer_id")
                .nullable()
                .references("employers")
                .cascade_on_delete();
            table.text("content");
            table.integer("sort").default(9999);
            table.timestamps();

            table.index(["employer_id"]);
        })
        .await
}
