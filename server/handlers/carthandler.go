package handlers

import (
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

// Cart Handlers
func (h *Handler) AddToCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req struct {
		ProductUUID string `json:"product_uuid"`
		Quantity    int    `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if req.Quantity < 1 {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Quantity must be at least 1", nil)
		return
	}

	err := h.CartService.AddToCart(r.Context(), userID, req.ProductUUID, req.Quantity)
	if err != nil {
		log.Error().Err(err).Msg("Error in AddToCart handler")
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Item added to cart", nil)
}

func (h *Handler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	cartItems, err := h.CartService.GetCart(r.Context(), userID)
	if err != nil {
		log.Error().Err(err).Msg("Error in GetCart handler")
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Cart items retrieved successfully", cartItems)
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	if req.Quantity < 1 {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Quantity must be at least 1", nil)
		return
	}

	if err := h.CartService.UpdateCartItem(r.Context(), userID, productUUID, req.Quantity); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Cart item updated successfully", nil)
}

func (h *Handler) RemoveFromCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	productUUID := chi.URLParam(r, "productUUID")
	if productUUID == "" {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Product UUID is required", nil)
		return
	}

	if err := h.CartService.RemoveFromCart(r.Context(), userID, productUUID); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Item removed from cart", nil)
}

func (h *Handler) ClearCart(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	if err := h.CartService.ClearCart(r.Context(), userID); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Cart cleared successfully", nil)
}
