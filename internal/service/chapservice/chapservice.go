package chapservice

import "e-commerce/internal/models"

type ChapService interface {
	CreatePayment(paymentReq *models.ChapPaymentRequest) (*models.ChapPaymentResponse, error)
	VerifyWebhookSignature(payload []byte, signature string) bool
	CheckPaymentStatus(transactionID string) (string, error)
	InitializePayment(order *models.Order, user *models.User) (string, error)
}
