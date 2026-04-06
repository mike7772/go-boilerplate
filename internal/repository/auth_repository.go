package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/mike7772/go-boilerplate/internal/models"
	"gorm.io/gorm"
)

type AuthRepository interface {
	CreateUserAuth(ctx context.Context, ua *models.UserAuth) error
	FindByEmail(ctx context.Context, email string) (*models.UserAuth, error)
	FindByProvider(ctx context.Context, provider models.AuthProvider, providerID string) (*models.UserAuth, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) (*models.UserAuth, error)
	UpdatePasswordHash(ctx context.Context, userID uuid.UUID, hash string) error

	CreatePasswordReset(ctx context.Context, pr *models.PasswordReset) error
	FindPasswordReset(ctx context.Context, tokenHash string) (*models.PasswordReset, error)
	DeletePasswordReset(ctx context.Context, id uuid.UUID) error
	DeleteExpiredPasswordResets(ctx context.Context, userID uuid.UUID) error
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) CreateUserAuth(ctx context.Context, ua *models.UserAuth) error {
	return r.db.WithContext(ctx).Create(ua).Error
}

func (r *authRepository) FindByEmail(ctx context.Context, email string) (*models.UserAuth, error) {
	var ua models.UserAuth
	err := r.db.WithContext(ctx).
		Joins("JOIN users ON users.id = user_auths.user_id").
		Where("users.email = ? AND user_auths.provider = ?", email, models.ProviderLocal).
		Preload("User").
		First(&ua).Error
	if err != nil {
		return nil, err
	}
	return &ua, nil
}

func (r *authRepository) FindByProvider(ctx context.Context, provider models.AuthProvider, providerID string) (*models.UserAuth, error) {
	var ua models.UserAuth
	err := r.db.WithContext(ctx).
		Where("provider = ? AND provider_id = ?", provider, providerID).
		Preload("User").
		First(&ua).Error
	if err != nil {
		return nil, err
	}
	return &ua, nil
}

func (r *authRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*models.UserAuth, error) {
	var ua models.UserAuth
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND provider = ?", userID, models.ProviderLocal).
		First(&ua).Error
	if err != nil {
		return nil, err
	}
	return &ua, nil
}

func (r *authRepository) UpdatePasswordHash(ctx context.Context, userID uuid.UUID, hash string) error {
	return r.db.WithContext(ctx).
		Model(&models.UserAuth{}).
		Where("user_id = ? AND provider = ?", userID, models.ProviderLocal).
		Update("password_hash", hash).Error
}

func (r *authRepository) CreatePasswordReset(ctx context.Context, pr *models.PasswordReset) error {
	return r.db.WithContext(ctx).Create(pr).Error
}

func (r *authRepository) FindPasswordReset(ctx context.Context, tokenHash string) (*models.PasswordReset, error) {
	var pr models.PasswordReset
	err := r.db.WithContext(ctx).
		Where("token_hash = ?", tokenHash).
		Preload("User").
		First(&pr).Error
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

func (r *authRepository) DeletePasswordReset(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.PasswordReset{}, "id = ?", id).Error
}

func (r *authRepository) DeleteExpiredPasswordResets(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND expires_at < NOW()", userID).
		Delete(&models.PasswordReset{}).Error
}
