package handlers

import (
	"e-commerce/internal/models"
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// Payment Handlers
func generateTxRef() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Intn(1000))
}

func (h *Handler) HandleCreatePayment(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	user, err := h.UserService.GetUserProfile(r.Context(), userID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to retrieve user info", nil)
		return
	}

	var req struct {
		Amount          string `json:"amount"`
		Currency        string `json:"currency"`
		FRONTENDBASEURL string `json:"FRONTEND_BASE_URL"`
		OrderID         string `json:"orderId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	txRef := generateTxRef()
	callbackURL := fmt.Sprintf("%s/webhook/payment?tx_ref=%s", h.serverBaseURL, txRef)

	paymentReq := &models.ChapaInitializeRequest{
		Amount:      req.Amount,
		Currency:    req.Currency,
		Email:       user.Email,
		FirstName:   user.Name,
		LastName:    "",
		PhoneNumber: user.Phone,
		TxRef:       txRef,
		CallbackURL: callbackURL,
		ReturnURL:   fmt.Sprintf("%s?tx_ref=%s", req.FRONTENDBASEURL, txRef),
		Customization: models.ChapaCustomization{
			Title:       "E-Commerce",
			Description: "Order Payment",
		},
		Meta: models.ChapaMeta{
			OrderID:   req.OrderID,
			TxRef:     txRef,
			AccountID: strconv.Itoa(userID),
		},
	}

	resp, err := h.CheckoutService.InitializePayment(r.Context(), userID, paymentReq)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	if resp.Status != "success" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, resp.Message, nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Payment initiated", map[string]string{
		"checkout_url": resp.Data.CheckoutURL,
	})
}


func (h *Handler) VerifyPayment(w http.ResponseWriter, r *http.Request) {
	txRef := chi.URLParam(r, "tx_ref")
	if txRef == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Transaction reference is required", nil)
		return
	}

	err := h.CheckoutService.VerifyPayment(r.Context(), txRef)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Payment verified", txRef)
}

func (h *Handler) HandlePaymentCallback(w http.ResponseWriter, r *http.Request) {
	txRef := r.URL.Query().Get("tx_ref")
	if txRef == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Transaction reference is required", nil)
		return
	}

	err := h.CheckoutService.VerifyPayment(r.Context(), txRef)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Callback received", nil)
}
