package notificationservice

import (
	"context"
	"encoding/json"
	"e-commerce/internal/models"
	"e-commerce/internal/repository"
	"fmt"
)

type notificationService struct {
	notificationRepo repository.NotificationRepository
}

func NewNotificationService(notificationRepo repository.NotificationRepository) NotificationService {
	return &notificationService{
		notificationRepo: notificationRepo,
	}
}

func (s *notificationService) CreateNotification(ctx context.Context, userID int, notificationType, message string, metadata map[string]interface{}) error {
	metadataBytes, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal notification metadata: %w", err)
	}

	notification := &models.Notification{
		UserID:   userID,
		Type:     notificationType,
		Message:  message,
		Metadata: string(metadataBytes),
		IsRead:   false,
	}

	return s.notificationRepo.Create(ctx, notification)
}

func (s *notificationService) GetNotificationsByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Notification, error) {
	return s.notificationRepo.FindByUserID(ctx, userID, page, limit)
}

func (s *notificationService) MarkNotificationAsRead(ctx context.Context, notificationID int) error {
	return s.notificationRepo.MarkAsRead(ctx, notificationID)
}
