use laravel::auth::Authenticate;
use laravel::http::middleware::Throttle;
use laravel::prelude::*;
use laravel::routing::resource;
use serde_json::json;

use crate::http::guards::ApiTokens;
use crate::http::handlers::{auth, subjects, users};

pub fn routes(route: &mut Router) {
    route
        .post("/auth/login", auth::login)
        .middleware(Throttle::per_minute(10).bucket("auth"));
    route
        .post("/auth/register", auth::register)
        .middleware(Throttle::per_minute(10).bucket("auth"));

    route.middleware(Authenticate::via::<ApiTokens>()).group(|route| {
        route.get("/auth/user", auth::user);
        route.post("/auth/refresh", auth::refresh);
        route.post("/auth/logout", auth::logout);
    });

    route
        .middleware(Authenticate::via::<ApiTokens>())
        .scope_bindings()
        .group(|route| {
            resource!(users);
            resource!(subjects);
            resource!(subjects::highlights::{index, store});
            route.get(
                "/subjects/{subject}/highlights/{subject_highlight}",
                subjects::highlights::show,
            );
            route.put(
                "/subjects/{subject}/highlights/{subject_highlight}",
                subjects::highlights::update,
            );
            route.patch(
                "/subjects/{subject}/highlights/{subject_highlight}",
                subjects::highlights::update,
            );
            route.delete(
                "/subjects/{subject}/highlights/{subject_highlight}",
                subjects::highlights::destroy,
            );
            resource!(subjects::skills);
            resource!(subjects::employers);
            resource!(subjects::employers::highlights::{index, store});
            route.get(
                "/subjects/{subject}/employers/{employer}/highlights/{employer_highlight}",
                subjects::employers::highlights::show,
            );
            route.put(
                "/subjects/{subject}/employers/{employer}/highlights/{employer_highlight}",
                subjects::employers::highlights::update,
            );
            route.patch(
                "/subjects/{subject}/employers/{employer}/highlights/{employer_highlight}",
                subjects::employers::highlights::update,
            );
            route.delete(
                "/subjects/{subject}/employers/{employer}/highlights/{employer_highlight}",
                subjects::employers::highlights::destroy,
            );
            resource!(subjects::educations);
            resource!(subjects::educations::highlights::{index, store});
            route.get(
                "/subjects/{subject}/educations/{education}/highlights/{education_highlight}",
                subjects::educations::highlights::show,
            );
            route.put(
                "/subjects/{subject}/educations/{education}/highlights/{education_highlight}",
                subjects::educations::highlights::update,
            );
            route.patch(
                "/subjects/{subject}/educations/{education}/highlights/{education_highlight}",
                subjects::educations::highlights::update,
            );
            route.delete(
                "/subjects/{subject}/educations/{education}/highlights/{education_highlight}",
                subjects::educations::highlights::destroy,
            );
        });

    route.get("/healthz", async || Json(json!({ "status": "ok" })));

    route.fallback(async || (StatusCode::NOT_FOUND, Json(json!({ "message": "Not Found" }))));
}
