package chapservice

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"e-commerce/internal/models"

	"github.com/pingcap/log"
)

type chapService struct {
	apiKey        string
	baseURL       string
	webhookSecret string
	httpClient    *http.Client
}

func NewChapService(apiKey, baseURL, webhookSecret string) ChapService {
	return &chapService{
		apiKey:        apiKey,
		baseURL:       baseURL,
		webhookSecret: webhookSecret,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *chapService) CreatePayment(paymentReq *models.ChapPaymentRequest) (*models.ChapPaymentResponse, error) {
	amountInCents := int64(paymentReq.Amount * 100)

	reqBody := models.CreatePaymentRequest{
		Amount:        amountInCents,
		Currency:      paymentReq.Currency,
		OrderID:       paymentReq.OrderID,
		CustomerEmail: paymentReq.CustomerEmail,
		CustomerName:  paymentReq.CustomerName,
		ReturnURL:     paymentReq.ReturnURL,
		WebhookURL:    paymentReq.WebhookURL,
		Description:   fmt.Sprintf("Payment for order %s", paymentReq.OrderID),
		Metadata: map[string]interface{}{
			"order_id":  paymentReq.OrderID,
			"timestamp": time.Now().Unix(),
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payment request: %v", err)
	}

	url := fmt.Sprintf("%s/payments", s.baseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.apiKey))
	req.Header.Set("Accept", "application/json")

	log.Debug("Creating payment with Chap")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send payment request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Error("Chap API returned error")
		return &models.ChapPaymentResponse{
			Success: false,
			Error:   fmt.Sprintf("Chap API error (status %d): %s", resp.StatusCode, string(body)),
		}, nil
	}

	var apiResp models.APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if !apiResp.Success {
		return &models.ChapPaymentResponse{
			Success: false,
			Error:   apiResp.Error,
		}, nil
	}

	return &models.ChapPaymentResponse{
		Success:       true,
		PaymentURL:    apiResp.Data.PaymentURL,
		TransactionID: apiResp.Data.ID,
	}, nil
}

func (s *chapService) InitializePayment(order *models.Order, user *models.User) (string, error) {
	paymentReq := &models.ChapPaymentRequest{
		Amount:        order.TotalAmount,
		Currency:      "ETB",
		OrderID:       order.UUID,
		CustomerEmail: user.Email,
		CustomerName:  user.Name,
		ReturnURL:     fmt.Sprintf("%s/payments/callback?order_id=%s", s.baseURL, order.UUID),
		WebhookURL:    fmt.Sprintf("%s/payments/webhook", s.baseURL),
	}

	// Generate nonce for security
	rand.Seed(time.Now().UnixNano())
	nonce := make([]byte, 16)
	rand.Read(nonce)

	// Add nonce to metadata
	paymentReq.Metadata = map[string]interface{}{
		"nonce":     hex.EncodeToString(nonce),
		"order_id":  order.UUID,
		"timestamp": time.Now().Unix(),
	}

	resp, err := s.CreatePayment(paymentReq)
	if err != nil {
		return "", fmt.Errorf("failed to create payment: %v", err)
	}

	if !resp.Success {
		return "", fmt.Errorf("payment initialization failed: %s", resp.Error)
	}

	return resp.PaymentURL, nil
}

func (s *chapService) VerifyWebhookSignature(payload []byte, signature string) bool {
	if s.webhookSecret == "" {
		log.Warn("Webhook secret not set, skipping signature verification")
		return true
	}

	mac := hmac.New(sha256.New, []byte(s.webhookSecret))
	mac.Write(payload)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expectedSignature), []byte(signature))
}

func (s *chapService) CheckPaymentStatus(transactionID string) (string, error) {
	url := fmt.Sprintf("%s/payments/%s", s.baseURL, transactionID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.apiKey))
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to check payment status: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Chap API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp models.APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %v", err)
	}

	return apiResp.Data.Status, nil
}
