package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthProvider string

const (
	ProviderLocal  AuthProvider = "local"
	ProviderGoogle AuthProvider = "google"
	ProviderGithub AuthProvider = "github"
)

// UserAuth holds authentication credentials per provider.
// One user can have multiple auth entries (local + SSO).
type UserAuth struct {
	ID           uuid.UUID    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID       uuid.UUID    `gorm:"type:uuid;not null;index" json:"user_id"`
	Provider     AuthProvider `gorm:"type:varchar(20);not null;index:idx_provider_providerid" json:"provider"`
	ProviderID   *string      `gorm:"type:varchar(255);index:idx_provider_providerid" json:"provider_id,omitempty"`
	PasswordHash *string      `gorm:"type:varchar(255)" json:"-"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (ua *UserAuth) BeforeCreate(tx *gorm.DB) error {
	ua.ID = uuid.New()
	return nil
}
