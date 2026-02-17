package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/metamedica/metamedica-notifications-system-sender/internal/model"
	"github.com/metamedica/metamedica-notifications-system-sender/internal/ses"
)

type NotificationHandler struct {
	mailSender ses.MailSender
}

func NewNotificationHandler(mailSender ses.MailSender) *NotificationHandler {
	return &NotificationHandler{
		mailSender: mailSender,
	}
}

func (h *NotificationHandler) ProcessSQSEvent(ctx context.Context, sqsEvent events.SQSEvent) error {
	for _, record := range sqsEvent.Records {
		log.Printf("Processing SQS message: %s", record.MessageId)

		var ebEvent model.EventBridgeEvent
		if err := json.Unmarshal([]byte(record.Body), &ebEvent); err != nil {
			log.Printf("Error unmarshaling EventBridge event: %v", err)
			continue
		}

		if err := h.handleEvent(ctx, ebEvent); err != nil {
			log.Printf("Error handling event %s: %v", ebEvent.DetailType, err)
			// En un sistema real, podríamos querer devolver error aquí para que SQS reintente
			// pero depende de si el error es transitorio o no.
			return err
		}
	}
	return nil
}

func (h *NotificationHandler) handleEvent(ctx context.Context, event model.EventBridgeEvent) error {
	switch event.DetailType {
	case "PasswordResetRequestedEvent":
		return h.handlePasswordReset(ctx, event.Detail)
	case "UserPasswordChangedEvent":
		return h.handlePasswordChanged(ctx, event.Detail)
	case "UserRegisteredEvent":
		return h.handleUserRegistered(ctx, event.Detail)
	default:
		log.Printf("Unhandled event type: %s", event.DetailType)
		return nil
	}
}

func (h *NotificationHandler) handleUserRegistered(ctx context.Context, detailRaw json.RawMessage) error {
	var detail model.UserRegisteredDetail
	if err := json.Unmarshal(detailRaw, &detail); err != nil {
		return fmt.Errorf("failed to unmarshal user registered detail: %w", err)
	}

	subject := "Bienvenido a Metamedica - Configura tu cuenta"
	setupLink := fmt.Sprintf("http://localhost:8080/setup-password?token=%s&email=%s", detail.PasswordSetupToken, detail.User.Email)

	body := fmt.Sprintf(`
		<h1>¡Bienvenido!</h1>
		<p>Tu cuenta ha sido creada exitosamente.</p>
		<p>Para configurar tu contraseña y acceder al sistema, haz clic en el siguiente enlace:</p>
		<a href="%s">%s</a>
	`, setupLink, setupLink)

	log.Printf("\n\n====================================================================================================")
	log.Printf("MAGIC LINK (DEVELOPMENT ONLY): %s", setupLink)
	log.Printf("====================================================================================================\n\n")

	log.Printf("Sending welcome email to %s", detail.User.Email)
	_ = h.mailSender.SendEmail(ctx, detail.User.Email, subject, body)
	return nil
}

func (h *NotificationHandler) handlePasswordReset(ctx context.Context, detailRaw json.RawMessage) error {
	var detail model.PasswordResetDetail
	if err := json.Unmarshal(detailRaw, &detail); err != nil {
		return fmt.Errorf("failed to unmarshal password reset detail: %w", err)
	}

	subject := "Restablecer tu contraseña - Metamedica"
	resetLink := fmt.Sprintf("http://localhost:8080/reset-password?token=%s&email=%s", detail.Token, detail.Email)

	body := fmt.Sprintf(`
		<h1>Hola</h1>
		<p>Has solicitado restablecer tu contraseña en Metamedica.</p>
		<p>Haz clic en el siguiente enlace para continuar:</p>
		<a href="%s">%s</a>
		<p>Si no solicitaste esto, puedes ignorar este correo.</p>
	`, resetLink, resetLink)

	log.Printf("\n\n====================================================================================================")
	log.Printf("PASSWORD RESET LINK (DEVELOPMENT ONLY): %s", resetLink)
	log.Printf("====================================================================================================\n\n")

	log.Printf("Sending password reset email to %s", detail.Email)
	_ = h.mailSender.SendEmail(ctx, detail.Email, subject, body)
	return nil
}

func (h *NotificationHandler) handlePasswordChanged(ctx context.Context, detailRaw json.RawMessage) error {
	// Reutilizamos el mismo modelo ya que tiene el email
	var detail model.PasswordResetDetail
	if err := json.Unmarshal(detailRaw, &detail); err != nil {
		return fmt.Errorf("failed to unmarshal password changed detail: %w", err)
	}

	subject := "Tu contraseña ha sido cambiada - Metamedica"
	body := `
		<h1>Seguridad de Metamedica</h1>
		<p>Te informamos que tu contraseña ha sido cambiada exitosamente.</p>
		<p>Si no realizaste este cambio, por favor contacta a soporte de inmediato.</p>
	`

	log.Printf("Sending password change confirmation email to %s", detail.Email)
	_ = h.mailSender.SendEmail(ctx, detail.Email, subject, body)
	return nil
}
