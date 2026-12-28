package cmd

import (
	"fmt"
	"html"
	"strings"

	"github.com/spf13/cobra"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/mail"
	"github.com/muety/wakapi/internal/utilities"
	"github.com/muety/wakapi/models"
)

const decemberUpdateSubject = "Introducing Organizations in Wakana"

const decemberUpdateBody = `<p>Hi everyone,</p>
<p>Here are the biggest updates we shipped in December:</p>
<ul>
<li><strong>Organizations</strong> — Invite teammates and see coding activity in a shared dashboard.</li>
<li><strong>AI line attribution</strong> — See how many lines were added by AI or written by people.</li>
<li><strong>Dashboard redesign</strong> — Scan your activity and trends more easily in the refreshed layout.</li>
<li><strong>Google sign-in</strong> — Sign in to Wakana with your Google account.</li>
</ul>
<p><strong>Coming soon:</strong> One-click deployment to DigitalOcean and AWS.</p>
<p><a href="%s">Visit Wakana</a></p>
<p>Thanks for using Wakana!</p>`

func init() {
	var send bool
	command := &cobra.Command{
		Use:   "send-december-update",
		Short: "Send the December product update to Wakana users",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return sendDecemberUpdate(cmd, send)
		},
	}
	command.Flags().StringVar(&cfgFile, "config", conf.DefaultConfigPath, "config file")
	command.Flags().BoolVar(&send, "send", false, "deliver the email via SMTP")
	rootCmd.AddCommand(command)
}

func sendDecemberUpdate(cmd *cobra.Command, send bool) error {
	config := conf.Load(cfgFile, "0.00.01")
	if send && (!config.Mail.Enabled || config.Mail.Provider != conf.MailProviderSmtp) {
		return fmt.Errorf("SMTP delivery is disabled")
	}

	db, pool, err := utilities.InitDB(config)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	var emails []string
	if err := db.WithContext(cmd.Context()).Model(&models.User{}).Distinct().Order("email").Pluck("email", &emails).Error; err != nil {
		return fmt.Errorf("list user email addresses: %w", err)
	}

	recipients := make([]models.MailAddress, 0, len(emails))
	seen := make(map[string]bool, len(emails))
	for _, email := range emails {
		email = strings.TrimSpace(email)
		if !models.ValidateIsValidEmail(email) || seen[email] {
			continue
		}
		seen[email] = true
		recipients = append(recipients, models.MailAddress(email))
	}
	if !send {
		cmd.Printf("Dry run: %d recipients for %q. Pass --send to deliver.\n", len(recipients), decemberUpdateSubject)
		return nil
	}

	body := fmt.Sprintf(decemberUpdateBody, html.EscapeString(config.Server.GetFrontendUri()))
	sender := mail.NewSMTPSendingService(config.Mail.Smtp)
	sent, failed := 0, 0
	for _, recipient := range recipients {
		if err := cmd.Context().Err(); err != nil {
			return fmt.Errorf("delivery stopped after %d sent and %d failed: %w", sent, failed, err)
		}
		message := &models.Mail{
			From:    models.MailAddress(config.Mail.Sender),
			To:      models.MailAddresses{recipient},
			Subject: decemberUpdateSubject,
		}
		if err := sender.Send(message.WithHTML(body)); err != nil {
			failed++
			cmd.PrintErrf("Delivery failed for %s: %v\n", recipient, err)
			continue
		}
		sent++
	}
	if failed > 0 {
		return fmt.Errorf("December update: %d sent, %d failed", sent, failed)
	}
	cmd.Printf("December update sent to %d recipients.\n", sent)
	return nil
}
