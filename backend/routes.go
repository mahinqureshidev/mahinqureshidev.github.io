package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"portfolio/handlers"
	"portfolio/middleware"
	"portfolio/utils"
)

func NewRouter(send handlers.SendContactFunc) http.Handler {
	mux := http.NewServeMux()
	auth, _ := AuthFromEnv()

	register(mux, "/api/v1/health", http.MethodGet, handlers.Health)
	register(mux, "/api/v1/profile", http.MethodGet, handlers.GetProfile)
	register(mux, "/api/v1/social-links", http.MethodGet, handlers.GetSocialLinks)
	register(mux, "/api/v1/skills", http.MethodGet, handlers.GetSkills)
	register(mux, "/api/v1/projects", http.MethodGet, handlers.GetProjects)
	register(mux, "/api/v1/projects/{id}", http.MethodGet, handlers.GetProject)
	register(mux, "/api/v1/experience", http.MethodGet, handlers.GetExperience)
	register(mux, "/api/v1/expertise", http.MethodGet, handlers.GetExpertise)
	register(mux, "/api/v1/contact-types", http.MethodGet, handlers.GetContactTypes)
	register(mux, "/api/v1/contact", http.MethodPost, middleware.RateLimit(5, handlers.Contact(send)))

	register(mux, "/api/v1/auth/login", http.MethodPost, middleware.RateLimit(8, auth.LoginHandler))
	register(mux, "/api/v1/auth/me", http.MethodGet, auth.Authenticate(auth.Me))
	register(mux, "/api/v1/auth/logout", http.MethodPost, auth.Authenticate(auth.LogoutHandler))
	register(mux, "/api/v1/admin/overview", http.MethodGet, auth.Authenticate(auth.Authorize(handlers.AdminOverview)))
	mux.HandleFunc("/", routeNotFound)

	frontendDir := os.Getenv("FRONTEND_DIR")
	if frontendDir == "" {
		frontendDir = "../frontend"
	}

	return &siteHandler{
		api:   middleware.CORS(os.Getenv("CONTACT_ALLOWED_ORIGIN"), mux),
		files: http.FileServer(http.Dir(frontendDir)),
	}
}

type methodHandler struct {
	method string
	next   http.HandlerFunc
}

func register(mux *http.ServeMux, path, method string, handler http.HandlerFunc) {
	mux.Handle(path, &methodHandler{method: method, next: handler})
}

func (h *methodHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != h.method {
		w.Header().Set("Allow", h.method)
		utils.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	h.next.ServeHTTP(w, r)
}

func routeNotFound(w http.ResponseWriter, r *http.Request) {
	utils.Error(w, http.StatusNotFound, "API route not found")
}

type siteHandler struct {
	api   http.Handler
	files http.Handler
}

func (h *siteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer recoverRequest(w)
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		h.api.ServeHTTP(w, r)
		return
	}
	h.files.ServeHTTP(w, r)
}

func recoverRequest(w http.ResponseWriter) {
	if err := recover(); err != nil {
		log.Print("HTTP handler panic")
		utils.Error(w, http.StatusInternalServerError, "Internal server error")
	}
}
