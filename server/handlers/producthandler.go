
package handlers

import (
	"e-commerce/internal/models"
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.ProductService.GetALLProducts(r.Context(), 1, 10)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to retrieve products", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Products retrieved successfully", products)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	product, err := h.ProductService.GetProduct(r.Context(), productUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Product not found", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Product retrieved successfully", product)
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	err := h.ProductService.CreateProduct(r.Context(), &product)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to create product", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusCreated, true, "Product created successfully", product)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	product.UUID = productUUID
	err := h.ProductService.UpdateProduct(r.Context(), &product)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to update product", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Product updated successfully", product)
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	err := h.ProductService.DeleteProduct(r.Context(), productUUID)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to delete product", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusNoContent, true, "Product deleted successfully", nil)
}

func (h *Handler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	productUUID := chi.URLParam(r, "productUUID")
	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	err := h.ProductService.UpdateStock(r.Context(), productUUID, req.Quantity)
	if err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to update product stock", nil)
		return
	}
	responses.WriteJSONResponse(w, http.StatusOK, true, "Product stock updated successfully", nil)
}
