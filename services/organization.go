package services

import (
	"errors"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrOrganizationSlugTaken          = errors.New("organization slug already exists")
	ErrOrganizationSlugInvalid        = errors.New("organization name cannot produce a valid slug")
	ErrOrganizationTimezoneInvalid    = errors.New("use an IANA time zone such as UTC or Africa/Accra")
	ErrOrganizationSupervisorRequired = errors.New("organization owner or admin required")
	ErrOrganizationOwnerRequired      = errors.New("organization owner required")
)

type OrganizationView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Timezone    string `json:"timezone"`
	Role        string `json:"role"`
}

// OrganizationService scopes operations to the authenticated account.
type OrganizationService struct {
	db     *gorm.DB
	userID string
}

func NewOrganizationService(db *gorm.DB, userID string) *OrganizationService {
	return &OrganizationService{db: db, userID: userID}
}

func (s *OrganizationService) Create(name, slug, description string) (OrganizationView, error) {
	autoSlug := slug == ""
	if autoSlug {
		slug = organizationSlugFromName(name)
		if slug == "" {
			return OrganizationView{}, ErrOrganizationSlugInvalid
		}
	}
	org := models.Organization{ID: uuid.NewString(), CreatedBy: s.userID, Name: name, Slug: slug, Description: description, Timezone: models.OrganizationDefaultTimezone}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		for suffix := 1; suffix <= 1000; suffix++ {
			candidate := slug
			if autoSlug && suffix > 1 {
				tail := strconv.Itoa(suffix)
				candidate = strings.TrimRight(slug[:min(len(slug), 255-len(tail))], "-") + tail
			}
			org.Slug = candidate
			result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&org)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				if autoSlug {
					continue
				}
				return ErrOrganizationSlugTaken
			}
			if err := tx.Create(&models.OrganizationMember{OrganizationID: org.ID, UserID: s.userID, Role: models.OrganizationOwner}).Error; err != nil {
				return err
			}
			return nil
		}
		return ErrOrganizationSlugTaken
	})
	return OrganizationView{ID: org.ID, Name: name, Slug: org.Slug, Description: description, Timezone: org.Timezone, Role: models.OrganizationOwner}, err
}

func organizationSlugFromName(name string) string {
	var slug strings.Builder
	slug.Grow(len(name))
	for _, char := range strings.ToLower(name) {
		if char >= 'a' && char <= 'z' || char >= '0' && char <= '9' {
			slug.WriteRune(char)
		}
	}
	value := slug.String()
	if len(value) < 3 {
		value += "org"
	}
	if len(value) > 255 {
		value = value[:255]
	}
	return value
}

func (s *OrganizationService) visible(db *gorm.DB) *gorm.DB {
	return db.Model(&models.Organization{}).
		Select("organizations.id, organizations.name, organizations.slug, organizations.description, organizations.timezone, m.role").
		Joins("JOIN organization_members AS m ON m.organization_id = organizations.id").
		Where("m.user_id = ?", s.userID)
}

func (s *OrganizationService) List() ([]OrganizationView, error) {
	orgs := []OrganizationView{}
	err := s.visible(s.db).Order("organizations.slug").Find(&orgs).Error
	return orgs, err
}

func (s *OrganizationService) Get(slug string) (OrganizationView, error) {
	var org OrganizationView
	err := s.visible(s.db).Where("organizations.slug = ?", slug).Take(&org).Error
	return org, err
}

// Lock both the organization and membership until the write commits.
func (s *OrganizationService) withLockedOrganization(slug string, write func(*gorm.DB, *OrganizationView) error) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var org OrganizationView
		if err := s.visible(tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("organizations.slug = ?", slug).Take(&org).Error; err != nil {
			return err
		}
		return write(tx, &org)
	})
}

func (s *OrganizationService) asOwner(slug string, write func(*gorm.DB, *OrganizationView) error) error {
	return s.withLockedOrganization(slug, func(tx *gorm.DB, org *OrganizationView) error {
		if org.Role != models.OrganizationOwner {
			return ErrOrganizationOwnerRequired
		}
		return write(tx, org)
	})
}

func (s *OrganizationService) Update(slug, name, description string) (OrganizationView, error) {
	var updated OrganizationView
	err := s.asOwner(slug, func(tx *gorm.DB, org *OrganizationView) error {
		updated = *org
		updated.Name = name
		updated.Description = description
		return tx.Model(&models.Organization{ID: org.ID}).Updates(map[string]any{"name": name, "description": description}).Error
	})
	return updated, err
}

func (s *OrganizationService) Delete(slug string) error {
	return s.asOwner(slug, func(tx *gorm.DB, org *OrganizationView) error {
		return tx.Delete(&models.Organization{ID: org.ID}).Error
	})
}

func (s *OrganizationService) UpdateTimezone(slug, timezone string) error {
	if timezone == "" || timezone == "Local" || len(timezone) > 255 {
		return ErrOrganizationTimezoneInvalid
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return ErrOrganizationTimezoneInvalid
	}
	return s.asOwner(slug, func(tx *gorm.DB, org *OrganizationView) error {
		return tx.Model(&models.Organization{ID: org.ID}).Update("timezone", timezone).Error
	})
}

func (s *OrganizationService) MemberForReporting(slug, memberID string) (OrganizationView, models.User, error) {
	var member models.User
	org, err := s.Get(slug)
	if err != nil {
		return org, member, err
	}
	if org.Role != models.OrganizationOwner && org.Role != models.OrganizationAdmin {
		return org, member, ErrOrganizationSupervisorRequired
	}
	err = s.db.Model(&models.User{}).
		Joins("JOIN organization_members AS member ON member.user_id = users.id").
		Where("member.organization_id = ? AND users.id = ?", org.ID, memberID).
		Where("EXISTS (SELECT 1 FROM organization_members AS viewer WHERE viewer.organization_id = member.organization_id AND viewer.user_id = ? AND viewer.role IN ?)", s.userID, []string{models.OrganizationOwner, models.OrganizationAdmin}).
		Take(&member).Error
	return org, member, err
}
