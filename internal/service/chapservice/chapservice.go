package chapservice

import "e-commerce/internal/models"

type ChapService interface {
	InitializePayment(paymentReq *models.ChapaInitializeRequest) (*models.ChapaInitializeResponse, error)
	VerifyPayment(tx_ref string) (*models.ChapaVerifyResponse, error)
}
