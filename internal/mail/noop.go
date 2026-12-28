package mail

import (
	"github.com/muety/wakapi/models"
	"log/slog"
)

type NoopSendingService struct{}

func (n *NoopSendingService) Send(mail *models.Mail) error {
	slog.Info("mail delivery disabled", "to", mail.To.Strings())
	return nil
}
