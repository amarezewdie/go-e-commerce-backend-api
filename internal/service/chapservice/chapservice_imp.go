package chapservice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"e-commerce/internal/models"
)

const (
	chapaAPIBaseURL = "https://api.chapa.co/v1"
)

type chapService struct {
	secretKey  string
	httpClient *http.Client
}

func NewChapService(secretKey string) ChapService {
	return &chapService{
		secretKey: secretKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *chapService) InitializePayment(paymentReq *models.ChapaInitializeRequest) (*models.ChapaInitializeResponse, error) {
	jsonData, err := json.Marshal(paymentReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payment request: %w", err)
	}

	url := fmt.Sprintf("%s/transaction/initialize", chapaAPIBaseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.secretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send payment request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("chapa API returned non-successful status code %d: %s", resp.StatusCode, string(body))
	}

	var chapaResp models.ChapaInitializeResponse
	if err := json.Unmarshal(body, &chapaResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal chapa response: %w", err)
	}

	return &chapaResp, nil
}

func (s *chapService) VerifyPayment(tx_ref string) (*models.ChapaVerifyResponse, error) {
	url := fmt.Sprintf("%s/transaction/verify/%s", chapaAPIBaseURL, tx_ref)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.secretKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send verification request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("chapa API returned non-successful status code %d: %s", resp.StatusCode, string(body))
	}

	var chapaResp models.ChapaVerifyResponse
	if err := json.Unmarshal(body, &chapaResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal chapa response: %w", err)
	}

	return &chapaResp, nil
}

