package routes

import (
	"net/http"

	goauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/auth"
	"app/handlers/educationhighlights"
	"app/handlers/employerhighlights"
	"app/handlers/subjecteducations"
	"app/handlers/subjectemployers"
	"app/handlers/subjecthighlights"
	"app/handlers/subjects"
	"app/handlers/subjectskills"
	"app/handlers/users"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/auth/login", auth.LoginHandler).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("auth"))
	route.Post("/auth/register", auth.RegisterHandler).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("auth"))

	guarded := route.Middleware(goauth.Via(apitokens.User))

	guarded.Get("/auth/user", auth.UserHandler)
	guarded.Post("/auth/refresh", auth.Refresh)
	guarded.Post("/auth/logout", auth.Logout)

	guarded.Resource("users", routing.Resource{
		Index:   users.Index,
		Store:   users.Store,
		Show:    users.Show,
		Update:  users.Update,
		Destroy: users.Destroy,
	})

	guarded.Resource("subjects", routing.Resource{
		Index:   subjects.Index,
		Store:   subjects.Store,
		Show:    subjects.Show,
		Update:  subjects.Update,
		Destroy: subjects.Destroy,
	})

	subjectScoped := guarded.Prefix("/subjects/{subject}")

	subjectScoped.Name("subjects.").Resource("highlights", routing.Resource{
		Index: subjecthighlights.Index,
		Store: subjecthighlights.Store,
	})
	subjectScoped.Get("/highlights/{subject_highlight}", subjecthighlights.Show)
	subjectScoped.Put("/highlights/{subject_highlight}", subjecthighlights.Update)
	subjectScoped.Patch("/highlights/{subject_highlight}", subjecthighlights.Update)
	subjectScoped.Delete("/highlights/{subject_highlight}", subjecthighlights.Destroy)

	subjectScoped.Resource("skills", routing.Resource{
		Index:   subjectskills.Index,
		Store:   subjectskills.Store,
		Show:    subjectskills.Show,
		Update:  subjectskills.Update,
		Destroy: subjectskills.Destroy,
	})

	subjectScoped.Resource("employers", routing.Resource{
		Index:   subjectemployers.Index,
		Store:   subjectemployers.Store,
		Show:    subjectemployers.Show,
		Update:  subjectemployers.Update,
		Destroy: subjectemployers.Destroy,
	})

	employerScoped := subjectScoped.Prefix("/employers/{employer}").Name("subjects.employers.")
	employerScoped.Resource("highlights", routing.Resource{
		Index: employerhighlights.Index,
		Store: employerhighlights.Store,
	})
	employerScoped.Get("/highlights/{employer_highlight}", employerhighlights.Show)
	employerScoped.Put("/highlights/{employer_highlight}", employerhighlights.Update)
	employerScoped.Patch("/highlights/{employer_highlight}", employerhighlights.Update)
	employerScoped.Delete("/highlights/{employer_highlight}", employerhighlights.Destroy)

	subjectScoped.Resource("educations", routing.Resource{
		Index:   subjecteducations.Index,
		Store:   subjecteducations.Store,
		Show:    subjecteducations.Show,
		Update:  subjecteducations.Update,
		Destroy: subjecteducations.Destroy,
	})

	educationScoped := subjectScoped.Prefix("/educations/{education}").Name("subjects.educations.")
	educationScoped.Resource("highlights", routing.Resource{
		Index: educationhighlights.Index,
		Store: educationhighlights.Store,
	})
	educationScoped.Get("/highlights/{education_highlight}", educationhighlights.Show)
	educationScoped.Put("/highlights/{education_highlight}", educationhighlights.Update)
	educationScoped.Patch("/highlights/{education_highlight}", educationhighlights.Update)
	educationScoped.Delete("/highlights/{education_highlight}", educationhighlights.Destroy)

	route.Get("/healthz", healthz)

	route.Fallback(func(*web.Request) *web.Response {
		return web.JSON(map[string]string{"message": "Not Found"}).WithStatus(http.StatusNotFound)
	})
}

func healthz(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok"})
}
