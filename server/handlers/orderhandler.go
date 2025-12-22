
package handlers

import (
	"e-commerce/pkg/http/responses"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetUserOrders(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	orders, err := h.OrderService.GetUserOrders(r.Context(), userID, 1, 10)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to retrieve orders", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Orders retrieved successfully", orders)
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	orderUUID := chi.URLParam(r, "orderUUID")
	order, err := h.OrderService.GetOrder(r.Context(), userID, orderUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Order not found", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Order retrieved successfully", order)
}

func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderUUID := chi.URLParam(r, "orderUUID")
	var req struct {
		Status string `json:"status"`
	}
	if err := r.ParseForm(); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	req.Status = r.Form.Get("status")
	err := h.OrderService.UpdateOrderStatus(r.Context(), orderUUID, req.Status)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to update order status", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Order status updated successfully", nil)
}
