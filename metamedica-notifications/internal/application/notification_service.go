package application

import (
	"context"
	"metamedica-notifications/domain"
)

type NotificationService struct {
	repo domain.INotificationRepository
}

func NewNotificationService(repo domain.INotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) MarkAsRead(ctx context.Context, userID string, notificationID string) error {
	// Business Logic: You can only read your own notifications
	// We assume simple auth check is done by handler extracting UserID
	return s.repo.UpdateStatus(ctx, userID, domain.NotificationID(notificationID), domain.StatusRead)
}

func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllAsRead(ctx, userID)
}

func (s *NotificationService) ArchiveNotification(ctx context.Context, userID string, notificationID string) error {
	return s.repo.UpdateStatus(ctx, userID, domain.NotificationID(notificationID), domain.StatusArchived)
}

func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.GetUnreadCount(ctx, userID)
}

func (s *NotificationService) ListNotifications(ctx context.Context, userID string, status *domain.DeliveryStatus, limit int, nextToken string) ([]domain.Notification, string, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	items, next, err := s.repo.FetchByUser(ctx, userID, status, limit, nextToken)
	if err != nil {
		return nil, "", err
	}

	return items, next, nil
}
