use laravel::db::Transaction;

pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("education", |table| {
            table.uuid("id").primary();
            table
                .foreign_uuid("subject_id")
                .nullable()
                .references("subjects")
                .cascade_on_delete();
            table.string("name");
            table.string("city").nullable();
            table.string("state").nullable();
            table.string("major_degree").nullable();
            table.boolean("earned_major_degree").default(false);
            table.string("minor_degree").nullable();
            table.boolean("earned_minor_degree").default(false);
            table.timestamps();
            table.date("started_at").nullable();
            table.date("ended_at").nullable();

            table.index(["subject_id"]);
        })
        .await
}
