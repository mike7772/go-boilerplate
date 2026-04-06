package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/mike7772/go-boilerplate/internal/errors"
	"github.com/mike7772/go-boilerplate/internal/models"
	"github.com/mike7772/go-boilerplate/internal/repository"
	"github.com/mike7772/go-boilerplate/internal/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (*models.User, error)
	Login(ctx context.Context, email, password, ip, userAgent string) (*TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	LogoutAll(ctx context.Context, userID uuid.UUID) error
	ForgotPassword(ctx context.Context, email string) (resetToken string, err error)
	ResetPassword(ctx context.Context, token, newPassword string) error
}

type authService struct {
	userRepo    repository.UserRepository
	authRepo    repository.AuthRepository
	sessionRepo repository.SessionRepository
	secret      string
}

func NewAuthService(
	userRepo repository.UserRepository,
	authRepo repository.AuthRepository,
	sessionRepo repository.SessionRepository,
	secret string,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		authRepo:    authRepo,
		sessionRepo: sessionRepo,
		secret:      secret,
	}
}

func (s *authService) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	// Check email not already taken
	existing, _ := s.userRepo.FindByEmail(email)
	if existing != nil {
		return nil, apperrors.Conflict("email already in use")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.Internal(err)
	}

	user := &models.User{Name: name, Email: email, Password: string(hash)}
	if err := s.userRepo.Create(user); err != nil {
		return nil, apperrors.Internal(err)
	}

	hashStr := string(hash)
	ua := &models.UserAuth{
		UserID:       user.ID,
		Provider:     models.ProviderLocal,
		PasswordHash: &hashStr,
	}
	if err := s.authRepo.CreateUserAuth(ctx, ua); err != nil {
		return nil, apperrors.Internal(err)
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password, ip, userAgent string) (*TokenPair, error) {
	ua, err := s.authRepo.FindByEmail(ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.Unauthorized("invalid credentials")
		}
		return nil, apperrors.Internal(err)
	}

	if ua.PasswordHash == nil {
		return nil, apperrors.Unauthorized("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*ua.PasswordHash), []byte(password)); err != nil {
		return nil, apperrors.Unauthorized("invalid credentials")
	}

	return s.createSession(ctx, ua.User, ip, userAgent)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	tokenHash := utils.HashToken(refreshToken)

	session, err := s.sessionRepo.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.Unauthorized("invalid or expired refresh token")
		}
		return nil, apperrors.Internal(err)
	}

	if session.IsExpired() {
		_ = s.sessionRepo.DeleteByID(ctx, session.ID)
		return nil, apperrors.Unauthorized("refresh token expired")
	}

	user, err := s.userRepo.FindByID(session.UserID.String())
	if err != nil {
		return nil, apperrors.Internal(err)
	}

	// Token rotation: delete old session, create new one
	if err := s.sessionRepo.DeleteByID(ctx, session.ID); err != nil {
		return nil, apperrors.Internal(err)
	}

	ip := ""
	ua := ""
	if session.IP != nil {
		ip = *session.IP
	}
	if session.UserAgent != nil {
		ua = *session.UserAgent
	}

	return s.createSession(ctx, *user, ip, ua)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := utils.HashToken(refreshToken)
	session, err := s.sessionRepo.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		// already gone — treat as success
		return nil
	}
	return s.sessionRepo.DeleteByID(ctx, session.ID)
}

func (s *authService) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	return s.sessionRepo.DeleteAllByUserID(ctx, userID)
}

func (s *authService) ForgotPassword(ctx context.Context, email string) (string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		// Don't reveal whether email exists
		return "", nil
	}

	// Clean up old tokens first
	_ = s.authRepo.DeleteExpiredPasswordResets(ctx, user.ID)

	plain, hashed, err := utils.GenerateRefreshToken()
	if err != nil {
		return "", apperrors.Internal(err)
	}

	pr := &models.PasswordReset{
		UserID:    user.ID,
		TokenHash: hashed,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	if err := s.authRepo.CreatePasswordReset(ctx, pr); err != nil {
		return "", apperrors.Internal(err)
	}

	// In production: send plain token via email. Here we return it for wiring.
	return plain, nil
}

func (s *authService) ResetPassword(ctx context.Context, token, newPassword string) error {
	tokenHash := utils.HashToken(token)

	pr, err := s.authRepo.FindPasswordReset(ctx, tokenHash)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.BadRequest("invalid or expired reset token")
		}
		return apperrors.Internal(err)
	}

	if pr.IsExpired() {
		_ = s.authRepo.DeletePasswordReset(ctx, pr.ID)
		return apperrors.BadRequest("reset token has expired")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperrors.Internal(err)
	}

	if err := s.authRepo.UpdatePasswordHash(ctx, pr.UserID, string(hash)); err != nil {
		return apperrors.Internal(err)
	}

	// Invalidate the reset token and all active sessions
	_ = s.authRepo.DeletePasswordReset(ctx, pr.ID)
	_ = s.sessionRepo.DeleteAllByUserID(ctx, pr.UserID)

	return nil
}

// createSession generates a token pair and persists the session.
func (s *authService) createSession(ctx context.Context, user models.User, ip, userAgent string) (*TokenPair, error) {
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, s.secret)
	if err != nil {
		return nil, apperrors.Internal(err)
	}

	plain, hashed, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, apperrors.Internal(err)
	}

	session := &models.Session{
		UserID:    user.ID,
		TokenHash: hashed,
		ExpiresAt: time.Now().Add(utils.RefreshTokenDuration),
	}
	if ip != "" {
		session.IP = &ip
	}
	if userAgent != "" {
		session.UserAgent = &userAgent
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, apperrors.Internal(err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: plain,
	}, nil
}
