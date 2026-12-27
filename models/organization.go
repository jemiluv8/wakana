package models

import "time"

type Organization struct {
	ID          string `gorm:"primaryKey"`
	Slug        string `gorm:"uniqueIndex;not null"`
	Name        string `gorm:"not null"`
	Description string `gorm:"not null"`
	Timezone    string `gorm:"not null;default:UTC"`
	CreatedBy   string `gorm:"not null;index"`
	Creator     *User  `gorm:"foreignKey:CreatedBy;constraint:OnDelete:RESTRICT" json:"-"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const OrganizationDefaultTimezone = "UTC"

const OrganizationOwner = "owner"
const OrganizationAdmin = "admin"

type OrganizationMember struct {
	OrganizationID string        `gorm:"primaryKey"`
	UserID         string        `gorm:"primaryKey;index"`
	Role           string        `gorm:"not null"`
	Organization   *Organization `gorm:"constraint:OnDelete:CASCADE"`
	User           *User         `gorm:"constraint:OnDelete:CASCADE"`
}

// OrganizationInvitation is consumed when the recipient accepts.
type OrganizationInvitation struct {
	ID             string `gorm:"uniqueIndex;not null"`
	OrganizationID string `gorm:"primaryKey"`
	UserID         string `gorm:"primaryKey"`
	TokenDigest    []byte `gorm:"not null" json:"-"`
	DeclinedAt     *time.Time
	ExpiresAt      time.Time     `gorm:"not null"`
	Organization   *Organization `gorm:"constraint:OnDelete:CASCADE"`
	User           *User         `gorm:"constraint:OnDelete:CASCADE"`
}
