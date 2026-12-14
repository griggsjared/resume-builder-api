use laravel::foundation::ApplicationBuilder;
use laravel::http::middleware::Throttle;
use laravel::{Application, model};

use crate::models::User;
use crate::routes;

laravel::db::migrations!(fn migrations = "database/migrations");

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_migrations(migrations())
        .with_schema(laravel::db::schema!("database/schema"))
        .with_auth(|auth, _| {
            auth.session::<model::Users<User>>();
        })
        .with_routing(|routing, _| {
            routing.api(routes::api::routes).api_prefix("").health("/up");
        })
        .with_middleware(|middleware, _| {
            middleware.api(|api| {
                api.append(Throttle::per_minute(60));
            });
        })
}

pub fn create() -> Application {
    configure().create()
}
