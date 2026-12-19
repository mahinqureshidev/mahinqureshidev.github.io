package handlers

import (
	"context"
	"net/http"

	"portfolio/models"
	"portfolio/services"
	"portfolio/utils"
)

type SendContactFunc func(context.Context, models.ContactRequest) error

type contactHandler struct {
	send SendContactFunc
}

func Contact(send SendContactFunc) http.HandlerFunc {
	h := &contactHandler{send: send}
	return h.handle
}

func (h *contactHandler) handle(w http.ResponseWriter, r *http.Request) {
	var request models.ContactRequest
	if err := utils.DecodeJSON(w, r, &request, 32768); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}
	if err := services.ValidateContact(&request); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.send(r.Context(), request); err != nil {
		utils.Error(w, http.StatusServiceUnavailable, "Email service unavailable. Please use the email address shown.")
		return
	}
	utils.JSON(w, http.StatusOK, map[string]any{"status": "sent"})
}
