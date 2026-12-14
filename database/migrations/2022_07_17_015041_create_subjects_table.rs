use laravel::db::Transaction;

pub async fn migrate(tx: &mut Transaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("subjects", |table| {
            table.uuid("id").primary();
            table
                .foreign_uuid("user_id")
                .nullable()
                .references("users")
                .null_on_delete();
            table.string("first_name");
            table.string("last_name").nullable();
            table.string("title").nullable();
            table.string("city").nullable();
            table.string("state").nullable();
            table.string("phone_number").nullable();
            table.string("email").nullable();
            table.text("overview").nullable();
            table.timestamps();

            table.index(["user_id"]);
        })
        .await
}
