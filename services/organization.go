package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrOrganizationSlugTaken     = errors.New("organization slug already exists")
	ErrOrganizationOwnerRequired = errors.New("organization owner required")
)

type OrganizationView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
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
	org := models.Organization{ID: uuid.NewString(), CreatedBy: s.userID, Name: name, Slug: slug, Description: description}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&org)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrOrganizationSlugTaken
		}
		return tx.Create(&models.OrganizationMember{OrganizationID: org.ID, UserID: s.userID, Role: models.OrganizationOwner}).Error
	})
	return OrganizationView{ID: org.ID, Name: name, Slug: slug, Description: description, Role: models.OrganizationOwner}, err
}

func (s *OrganizationService) visible(db *gorm.DB) *gorm.DB {
	return db.Model(&models.Organization{}).
		Select("organizations.id, organizations.name, organizations.slug, organizations.description, m.role").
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
