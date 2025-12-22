package notificationservice

import (
	"context"
	"e-commerce/internal/models"
)

type NotificationService interface {
	CreateNotification(ctx context.Context, userID int, notificationType, message string, metadata map[string]interface{}) error
	GetNotificationsByUserID(ctx context.Context, userID int, page, limit int) ([]*models.Notification, error)
	MarkNotificationAsRead(ctx context.Context, notificationID int) error
}
