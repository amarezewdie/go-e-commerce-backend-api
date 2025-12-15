package callbackservice

import (
	"e-commerce/internal/managers/smsmanger"
	"e-commerce/internal/models"
	"e-commerce/internal/repository"
	"e-commerce/internal/service/chapservice"
	"e-commerce/pkg/http/responses"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

type callbackService struct {
	orderRepo   repository.OrderRepository
	paymentRepo repository.PaymentRepository
	chapService chapservice.ChapService
	smsService  smsmanger.SmsService
}

func NewCallbackService(orderRepo repository.OrderRepository, paymentRepo repository.PaymentRepository, chapService chapservice.ChapService, smsService smsmanger.SmsService) CallbackService {
	return &callbackService{
		orderRepo:   orderRepo,
		paymentRepo: paymentRepo,
		chapService: chapService,
		smsService:  smsService,
	}
}

func (s *callbackService) PaymentCallback(w http.ResponseWriter, r *http.Request) {
	log.Info().Msg("Handler: Received payment callback")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error().Err(err).Msg("Handler: Failed to read callback payload")
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid callback payload", nil)
		return
	}

	// Verify webhook signature
	signature := r.Header.Get("X-Chap-Signature")
	if !s.chapService.VerifyWebhookSignature(body, signature) {
		log.Error().Msg("Handler: Invalid webhook signature")
		responses.WriteJSONResponse(w, http.StatusUnauthorized, false, "Invalid webhook signature", nil)
		return
	}

	var callback models.CallbackData
	if err := json.Unmarshal(body, &callback); err != nil {
		log.Error().Err(err).Msg("Handler: Failed to decode callback payload")
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Invalid callback payload format", nil)
		return
	}

	log.Info().Msgf("Handler: Callback received - OrderID: %s, PaymentStatus: %s, Amount: %.2f",
		callback.OrderID, callback.PaymentStatus, callback.TotalAmount)

	if callback.OrderID == "" {
		log.Error().Msg("Handler: Missing order_id in callback payload")
		responses.WriteJSONResponse(w, http.StatusBadRequest, false, "Missing order_id in callback", nil)
		return
	}

	order, err := s.orderRepo.FindByUUID(r.Context(), callback.OrderID)
	if err != nil {
		log.Error().Err(err).Msgf("Handler: Order not found for order_id: %s", callback.OrderID)
		responses.WriteJSONResponse(w, http.StatusNotFound, false, "Order not found for order_id: "+callback.OrderID, nil)
		return
	}

	log.Info().Msgf("Handler: Found order ID %d for order_id: %s", order.ID, callback.OrderID)

	newStatus := "failed"
	if strings.ToLower(callback.PaymentStatus) == "success" {
		newStatus = "paid"
	}

	if strings.ToLower(order.PaymentStatus) == newStatus {
		log.Info().Msgf("Handler: Payment for order ID %d already processed as %s. Skipping duplicate callback.", order.ID, newStatus)
		responses.WriteJSONResponse(w, http.StatusOK, true, "Payment already processed", nil)
		return
	}

	if err := s.orderRepo.UpdateStatus(r.Context(), order.ID, "processing", newStatus); err != nil {
		responses.WriteJSONResponse(w, http.StatusInternalServerError, false, "Failed to update payment status", nil)
		return
	}

	if newStatus == "paid" {
		// In a real app, you would get the user's phone number from the user service
		phoneNumberForSMS := "251911111111"

		if phoneNumberForSMS == "" {
			log.Error().Msg("Handler: Cannot send SMS - no valid phone number available")
		} else {
			totalAmount := callback.TotalAmount
			if totalAmount == 0 {
				totalAmount = order.TotalAmount
				log.Info().Msgf("Handler: Using order amount %.2f (callback total_amount was 0)", totalAmount)
			} else {
				log.Info().Msgf("Handler: Using callback total_amount %.2f for SMS", totalAmount)
			}

			totalAmount = math.Round(totalAmount*100) / 100

			message := fmt.Sprintf("Your payment of %.2f for order %s was successful.", totalAmount, order.UUID)
			if err := s.smsService.SendSMS(phoneNumberForSMS, message); err != nil {
				log.Error().Err(err).Msg("Handler: Failed to send payment SMS")
			}
		}
	}

	responses.WriteJSONResponse(w, http.StatusOK, true, "Payment status updated", map[string]interface{}{
		"order_id":       order.ID,
		"payment_status": newStatus,
	})
}

// formatPhoneNumber and convertToLocalFormat are not implemented as they are specific to the provided snippet's context
// and we don't have enough information to implement them correctly.
func formatPhoneNumber(phone, bank string) string {
	return phone
}

func convertToLocalFormat(phone string) string {
	return phone
}
