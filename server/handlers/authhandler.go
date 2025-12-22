
package handlers

import (
	"e-commerce/internal/models"
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"net/http"
)

// Auth Handlers
func (h *Handler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var RegisterReq struct {
		Name     string `json:"name" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6"`
		Phone    string `json:"phone,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&RegisterReq); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	user := &models.User{
		UUID:         models.GenerateUUID(),
		Name:         RegisterReq.Name,
		Email:        RegisterReq.Email,
		Phone:        RegisterReq.Phone,
		PasswordHash: RegisterReq.Password,
		Role:         "user",
	}

	authResp, err := h.AuthService.RegisterUser(r.Context(), user)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusCreated, true, "User registered successfully", authResp)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	authResp, err := h.AuthService.LoginUser(r.Context(), req.Email, req.Password)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusUnauthorized, false, "Invalid credentials", nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Login successful", authResp)
}
