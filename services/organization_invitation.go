package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvitationManagerRequired = errors.New("organization owner or admin required")
	ErrInvitationConflict        = errors.New("account is already a member or has a pending invitation")
	ErrInvitationDelivery        = errors.New("could not send invitation email")
	ErrInvitationRecipient       = errors.New("recipient account not found")
	ErrInvalidInvitation         = errors.New("invalid or expired invitation")
)

type InvitationMailer interface {
	SendOrganizationInvitation(recipient, name, slug, token string, expires time.Time) error
}

type InvitationView struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
	Status    string    `json:"status"`
}

func (s *OrganizationService) manageInvitations(slug string, fn func(*gorm.DB, *OrganizationView) error) error {
	return s.withLockedOrganization(slug, func(tx *gorm.DB, org *OrganizationView) error {
		if org.Role != models.OrganizationOwner && org.Role != models.OrganizationAdmin {
			return ErrInvitationManagerRequired
		}
		return fn(tx, org)
	})
}

func (s *OrganizationService) Invitations(slug string) ([]InvitationView, error) {
	views := []InvitationView{}
	err := s.manageInvitations(slug, func(tx *gorm.DB, org *OrganizationView) error {
		return tx.Model(&models.OrganizationInvitation{}).
			Select("organization_invitations.id, users.email, expires_at, CASE WHEN declined_at IS NOT NULL THEN 'declined' WHEN expires_at > ? THEN 'pending' ELSE 'expired' END AS status", time.Now().UTC()).
			Joins("JOIN users ON users.id = organization_invitations.user_id").
			Where("organization_id = ?", org.ID).Order("expires_at DESC").Scan(&views).Error
	})
	return views, err
}

func invitationToken() (string, []byte, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", nil, err
	}
	token := hex.EncodeToString(secret[:])
	digest := sha256.Sum256([]byte(token))
	return token, digest[:], nil
}

func (s *OrganizationService) Invite(slug, email string, mailer InvitationMailer) error {
	token, digest, err := invitationToken()
	if err != nil {
		return err
	}
	var invitation models.OrganizationInvitation
	var name string
	err = s.asOwner(slug, func(tx *gorm.DB, org *OrganizationView) error {
		var recipients []models.User
		if err := tx.Select("id").Where("LOWER(email) = ?", email).Limit(2).Find(&recipients).Error; err != nil {
			return err
		}
		if len(recipients) != 1 {
			return ErrInvitationRecipient
		}
		recipient := recipients[0]
		var members int64
		if err := tx.Model(&models.OrganizationMember{}).Where("organization_id = ? AND user_id = ?", org.ID, recipient.ID).Count(&members).Error; err != nil {
			return err
		}
		if members != 0 {
			return ErrInvitationConflict
		}
		name = org.Name
		now := time.Now().UTC()
		invitation = models.OrganizationInvitation{ID: uuid.NewString(), OrganizationID: org.ID, UserID: recipient.ID, TokenDigest: digest, ExpiresAt: now.Add(7 * 24 * time.Hour)}
		if err := tx.Where("organization_id = ? AND user_id = ? AND (expires_at <= ? OR declined_at IS NOT NULL)", org.ID, recipient.ID, now).Delete(&models.OrganizationInvitation{}).Error; err != nil {
			return err
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&invitation)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrInvitationConflict
		}
		return nil
	})
	if err != nil {
		return err
	}

	return s.deliver(mailer, name, slug, email, token, invitation, nil)
}

func (s *OrganizationService) ResendInvitation(slug, id string, mailer InvitationMailer) error {
	token, digest, err := invitationToken()
	if err != nil {
		return err
	}
	var previous, next models.OrganizationInvitation
	var name, email string
	err = s.manageInvitations(slug, func(tx *gorm.DB, org *OrganizationView) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("organization_id = ? AND id = ? AND declined_at IS NULL", org.ID, id).Take(&previous).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidInvitation
			}
			return err
		}
		var user models.User
		if err := tx.Select("email").Where("id = ?", previous.UserID).Take(&user).Error; err != nil {
			return err
		}
		name, email = org.Name, user.Email
		next = previous
		next.TokenDigest = digest
		next.ExpiresAt = time.Now().UTC().Add(7 * 24 * time.Hour)
		return tx.Model(&models.OrganizationInvitation{}).Where("id = ?", id).Select("TokenDigest", "ExpiresAt").Updates(&next).Error
	})
	if err != nil {
		return err
	}
	return s.deliver(mailer, name, slug, email, token, next, &previous)
}

// SMTP runs outside the transaction. Undo only this attempt on failure,
// leaving any concurrent resend or acceptance untouched.
func (s *OrganizationService) deliver(mailer InvitationMailer, name, slug, email, token string, invitation models.OrganizationInvitation, previous *models.OrganizationInvitation) error {
	if err := mailer.SendOrganizationInvitation(email, name, slug, token, invitation.ExpiresAt); err == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.db.Statement.Context), 5*time.Second)
	defer cancel()
	attempt := s.db.WithContext(ctx).Model(&models.OrganizationInvitation{}).Where("id = ? AND token_digest = ?", invitation.ID, invitation.TokenDigest)
	var err error
	if previous == nil {
		err = attempt.Delete(&models.OrganizationInvitation{}).Error
	} else {
		err = attempt.Select("TokenDigest", "ExpiresAt").Updates(previous).Error
	}
	if err != nil {
		return err
	}
	return ErrInvitationDelivery
}

func (s *OrganizationService) AcceptInvitation(slug, token string) (OrganizationView, error) {
	digest := sha256.Sum256([]byte(token))
	var view OrganizationView
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var org models.Organization
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("slug = ?", slug).Take(&org).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidInvitation
			}
			return err
		}
		// Consume the token and create membership in the same transaction.
		result := tx.Where("organization_id = ? AND user_id = ? AND token_digest = ? AND declined_at IS NULL AND expires_at > ?", org.ID, s.userID, digest[:], time.Now().UTC()).Delete(&models.OrganizationInvitation{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvalidInvitation
		}
		member := models.OrganizationMember{OrganizationID: org.ID, UserID: s.userID, Role: "member"}
		if err := tx.Create(&member).Error; err != nil {
			return err
		}
		view = OrganizationView{ID: org.ID, Slug: slug, Name: org.Name, Description: org.Description, Timezone: org.Timezone, Role: member.Role}
		return nil
	})
	return view, err
}

type MemberView struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (s *OrganizationService) Members(slug string) ([]MemberView, error) {
	members := []MemberView{}
	err := s.manageInvitations(slug, func(tx *gorm.DB, org *OrganizationView) error {
		return tx.Model(&models.OrganizationMember{}).Select("users.email, organization_members.role").Joins("JOIN users ON users.id=organization_members.user_id").Where("organization_id = ?", org.ID).Order("users.email").Scan(&members).Error
	})
	return members, err
}

type InvitationPreview struct {
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *OrganizationService) pendingInvitation(slug, token string) *gorm.DB {
	digest := sha256.Sum256([]byte(token))
	org := s.db.Model(&models.Organization{}).Select("id").Where("slug = ?", slug)
	return s.db.Model(&models.OrganizationInvitation{}).Where("organization_id IN (?) AND user_id = ? AND token_digest = ? AND declined_at IS NULL AND expires_at > ?", org, s.userID, digest[:], time.Now().UTC())
}

func (s *OrganizationService) PreviewInvitation(slug, token string) (InvitationPreview, error) {
	var preview InvitationPreview
	err := s.pendingInvitation(slug, token).Select("organizations.name, users.email, organization_invitations.expires_at").Joins("JOIN organizations ON organizations.id=organization_invitations.organization_id JOIN users ON users.id=organization_invitations.user_id").Take(&preview).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return preview, ErrInvalidInvitation
	}
	return preview, err
}

func (s *OrganizationService) RejectInvitation(slug, token string) error {
	result := s.pendingInvitation(slug, token).Update("declined_at", time.Now().UTC())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInvalidInvitation
	}
	return nil
}
