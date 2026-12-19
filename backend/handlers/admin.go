package handlers

import (
	"net/http"
	"os"

	"portfolio/repository"
	"portfolio/utils"
)

func AdminOverview(w http.ResponseWriter, r *http.Request) {
	// Report service configuration, never credentials or signing keys.
	contactConfigured := os.Getenv("RESEND_API_KEY") != "" &&
		os.Getenv("CONTACT_FROM") != "" &&
		os.Getenv("CONTACT_TO") != ""

	utils.JSON(w, http.StatusOK, map[string]any{
		"profile_name":       repository.Profile().Name,
		"project_count":      len(repository.Projects()),
		"skill_count":        len(repository.Skills()),
		"contact_configured": contactConfigured,
	})
}
