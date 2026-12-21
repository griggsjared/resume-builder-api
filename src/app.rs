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
            // Platform health probes arrive on an internal hostname, which
            // the default host check rejects before routing. TRUSTED_HOSTS
            // lists extra hosts to accept, so /healthz answers probes too.
            if let Some(hosts) = trusted_hosts() {
                middleware.trust_hosts(hosts);
            }

            middleware.api(|api| {
                api.append(Throttle::per_minute(60));
            });
        })
}

fn trusted_hosts() -> Option<Vec<String>> {
    let extra = std::env::var("TRUSTED_HOSTS").ok()?;
    let extras: Vec<String> = extra
        .split(',')
        .map(|host| host.trim().to_string())
        .filter(|host| !host.is_empty())
        .collect();

    if extras.is_empty() {
        return None;
    }

    let app_url = std::env::var("APP_URL").ok()?;
    let authority = app_url.split("://").nth(1).unwrap_or(&app_url);
    let host = authority.split('/').next()?.trim();

    if host.is_empty() {
        return None;
    }

    // The list replaces the default, so the APP_URL host must be included.
    let mut hosts = vec![host.to_string()];
    hosts.extend(extras);

    Some(hosts)
}

pub fn create() -> Application {
    configure().create()
}
