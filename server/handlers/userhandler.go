
package handlers

import (
	"e-commerce/internal/models"
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"net/http"
)

func (h *Handler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	user, err := h.UserService.GetUserProfile(r.Context(), userID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "User not found", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "User profile retrieved successfully", user)
}

func (h *Handler) UpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	user.ID = userID
	err := h.UserService.UpdateUserProfile(r.Context(), &user)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to update user profile", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "User profile updated successfully", user)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	err := h.UserService.DeleteUser(r.Context(), userID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to delete user", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusNoContent, true, "User deleted successfully", nil)
}
