package domain

import (
	"context"
	"time"
)

// NotificationID - Value Object
type NotificationID string

// DeliveryStatus - Enum para el estado de la notificación
type DeliveryStatus string

const (
	StatusUnread   DeliveryStatus = "UNREAD"
	StatusRead     DeliveryStatus = "READ"
	StatusArchived DeliveryStatus = "ARCHIVED"
)

// NotificationChannel - Enum para los canales de notificación
type NotificationChannel string

const (
	ChannelWebSocket NotificationChannel = "WEBSOCKET"
	ChannelEmail     NotificationChannel = "EMAIL"
	ChannelWhatsApp  NotificationChannel = "WHATSAPP"
)

// Notification - Aggregate Root
type Notification struct {
	ID           NotificationID        `json:"id" validate:"required"`
	UserID       string                `json:"user_id" validate:"required"`
	ResourceID   string                `json:"resource_id,omitempty"`    // ID del recurso relacionado (ej: appointment_id)
	ResourceType string                `json:"resource_type,omitempty"`  // Tipo de recurso (ej: APPOINTMENT, INVOICE)
	Type         string                `json:"type" validate:"required"` // Ej: APPOINTMENT_REMINDER
	Channels     []NotificationChannel `json:"channels" validate:"required,min=1"`
	GroupID      string                `json:"group_id,omitempty"` // Para agrupar notificaciones (ej: chat_thread_id)
	Priority     int                   `json:"priority" validate:"min=1,max=3"`
	Content      Payload               `json:"content" validate:"required"`
	Metadata     map[string]string     `json:"metadata"` // IDs de recursos FHIR relacionados
	Status       DeliveryStatus        `json:"status"`
	CreatedAt    time.Time             `json:"created_at"`
	ReadAt       *time.Time            `json:"read_at,omitempty"`
}

// Payload - Value Object
type Payload struct {
	Title    string `json:"title" validate:"required"`
	Body     string `json:"body" validate:"required"`
	Link     string `json:"link,omitempty"`
	ImageURL string `json:"image_url,omitempty"` // URL para imagen/avatar
}

// INotificationRepository - Puerto de Infraestructura
type INotificationRepository interface {
	Save(ctx context.Context, n *Notification) error
	UpdateStatus(ctx context.Context, userID string, id NotificationID, status DeliveryStatus) error
	MarkAllAsRead(ctx context.Context, userID string) error
	GetUnreadCount(ctx context.Context, userID string) (int, error)
	FetchByUser(ctx context.Context, userID string, status *DeliveryStatus, limit int, nextToken string) ([]Notification, string, error)
}
