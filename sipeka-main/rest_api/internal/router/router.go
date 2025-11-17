package router

import (
	"net/http"
	"sipeka/internal/handler"
	"sipeka/pkg/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(db *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	// start auth endpoint
	mux.HandleFunc("/api/auth/signin", handler.SignIn(db))
	mux.HandleFunc("/api/auth/signup/job_seeker", handler.SignUpJobSeeker(db))
	mux.HandleFunc("/api/auth/signup/company", handler.SignUpCompany(db))
	// end auth endpoint

	mux.Handle("/api/me", middleware.AuthMiddleware(http.HandlerFunc(handler.GetMe(db))))

	// start job seeker endpoint
	mux.Handle("/api/me/job_seeker",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.GetJobSeekerProfile(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/update",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.UpdateJobSeekerProfile(db))),
		),
	)
	// end job seeker endpoint

	// start education endpoint
	mux.Handle("/api/me/job_seeker/educations",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.GetEducations(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/educations/create",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.CreateEducation(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/educations/update/",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.UpdateEducation(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/educations/delete/",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.DeleteEducation(db))),
		),
	)
	// end education endpoint

	// start experience endpoint
	mux.Handle("/api/me/job_seeker/experiences",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.GetExperiences(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/experiences/create",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.CreateExperience(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/experiences/update/",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.UpdateExperience(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/experiences/delete/",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.DeleteExperience(db))),
		),
	)
	// end experience endpoint

	// start company endpoint
	mux.Handle("/api/me/company",
		middleware.AuthMiddleware(
			middleware.CompanyOnly(http.HandlerFunc(handler.GetCompanyProfile(db))),
		),
	)

	mux.Handle("/api/me/company/update",
		middleware.AuthMiddleware(
			middleware.CompanyOnly(http.HandlerFunc(handler.UpdateCompanyProfile(db))),
		),
	)
	// end company endpoint

	// start skill endpoint
	mux.Handle("/api/me/job_seeker/skills",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.GetSkills(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/skills/create",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.CreateSkill(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/skills/update",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.UpdateSkill(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/skills/delete",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.DeleteSkill(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/skills/normalize",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.BatchNormalizeSkills(db))),
		),
	)
	// end skill endpoint

	// start organization endpoint
	mux.Handle("/api/me/job_seeker/organizations",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.GetOrganizations(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/organizations/create",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.CreateOrganization(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/organizations/update",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.UpdateOrganization(db))),
		),
	)

	mux.Handle("/api/me/job_seeker/organizations/delete",
		middleware.AuthMiddleware(
			middleware.JobSeekerOnly(http.HandlerFunc(handler.DeleteOrganization(db))),
		),
	)
	// end organization endpoint

	return mux
}
