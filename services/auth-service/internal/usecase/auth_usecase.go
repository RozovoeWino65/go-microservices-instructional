package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/reddit-clone/auth-service/internal/domain"
)

// AuthUsecase implements domain.AuthUsecase.
type AuthUsecase struct {
	users         domain.UserRepository
	jwtSecret     []byte
	jwtExpiration time.Duration
}

// NewAuthUsecase builds the usecase with its dependencies.
func NewAuthUsecase(users domain.UserRepository, jwtSecret string, jwtExpiration time.Duration) *AuthUsecase {
	return &AuthUsecase{users: users, jwtSecret: []byte(jwtSecret), jwtExpiration: jwtExpiration}
}

// Register validates input, hashes the password and persists the account.
func (u *AuthUsecase) Register(ctx context.Context, req domain.RegisterRequest) (*domain.User, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if len(req.Username) < 3 {
		return nil, &domain.ValidationError{Message: "username must be at least 3 characters"}
	}
	if !strings.Contains(req.Email, "@") || len(req.Email) < 5 {
		return nil, &domain.ValidationError{Message: "a valid email is required"}
	}
	if len(req.Password) < 6 {
		return nil, &domain.ValidationError{Message: "password must be at least 6 characters"}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
	}
	if err := u.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login verifies credentials against either username or email and issues a JWT.
func (u *AuthUsecase) Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	identifier := strings.TrimSpace(req.Username)
	if identifier == "" {
		identifier = strings.TrimSpace(req.Email)
	}
	if identifier == "" || req.Password == "" {
		return nil, &domain.ValidationError{Message: "username/email and password are required"}
	}

	user, err := u.users.GetByUsername(ctx, identifier)
	if errors.Is(err, domain.ErrUserNotFound) {
		user, err = u.users.GetByEmail(ctx, strings.ToLower(identifier))
	}
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCreds
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCreds
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, err
	}
	return &domain.LoginResponse{Token: token, User: *user}, nil
}

// GetProfile returns the account for the given authenticated user id.
func (u *AuthUsecase) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &domain.ValidationError{Message: "missing user id"}
	}
	return u.users.GetByID(ctx, userID)
}

func (u *AuthUsecase) generateToken(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":      user.ID,
		"username": user.Username,
		"email":    user.Email,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(u.jwtExpiration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(u.jwtSecret)
}
