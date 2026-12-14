use laravel::db::Transaction;

pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("skills", |table| {
            table.uuid("id").primary();
            table
                .foreign_uuid("subject_id")
                .nullable()
                .references("subjects")
                .cascade_on_delete();
            table.string("name");
            table.string("category").nullable();
            table.integer("sort").default(9999);
            table.timestamps();

            table.index(["subject_id"]);
        })
        .await
}
