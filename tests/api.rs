use laravel::testing::prelude::*;

#[laravel::test]
async fn the_healthz_endpoint_reports_ok(app: Application) {
    app.get("/healthz")
        .await
        .assert_ok()
        .assert_json(json!({ "status": "ok" }));
}

#[laravel::test]
async fn unknown_routes_return_a_json_404(app: Application) {
    app.get("/no-such-route")
        .await
        .assert_not_found()
        .assert_json(json!({ "message": "Not Found" }));
}
