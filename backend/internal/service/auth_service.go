package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	"warungkita/internal/models"
	"warungkita/internal/repository"
	"warungkita/internal/utils"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

//@service:auth-interface-begin
type AuthService interface {
	Register(email, password, name, phone string) (*models.User, error)
	Login(email, password string) (accessToken, refreshToken string, user *models.User, err error)
	RefreshToken(refreshToken string) (newAccessToken, newRefreshToken string, err error)
	Logout(userID uuid.UUID, refreshToken string) error
	ValidateToken(tokenString string) (*utils.JWTClaims, error)
	GetUserByID(userID uuid.UUID) (*models.User, error)
	UpdateProfile(userID uuid.UUID, name, phone string) (*models.User, error)
}
//@service:auth-interface-end

//@service:auth-implementation-begin
type authService struct {
	userRepo repository.UserRepository
	redis    *redis.Client
	ctx      context.Context
}

func NewAuthService(userRepo repository.UserRepository, redis *redis.Client) AuthService {
	return &authService{
		userRepo: userRepo,
		redis:    redis,
		ctx:      context.Background(),
	}
}

func (s *authService) Register(email, password, name, phone string) (*models.User, error) {
	// Check if user exists
	existingUser, _ := s.userRepo.FindByEmail(email)
	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		Email:    email,
		Password: hashedPassword,
		Name:     name,
		Phone:    phone,
		Role:     models.RoleUser,
		IsActive: true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	// Clear password before returning
	user.Password = ""
	return user, nil
}

func (s *authService) Login(email, password string) (string, string, *models.User, error) {
	// Find user
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", "", nil, errors.New("invalid email or password")
	}

	// Check if user is active
	if !user.IsActive {
		return "", "", nil, errors.New("account is disabled")
	}

	// Verify password
	if !utils.CheckPassword(password, user.Password) {
		return "", "", nil, errors.New("invalid email or password")
	}

	// Generate tokens
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return "", "", nil, errors.New("failed to generate access token")
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", nil, errors.New("failed to generate refresh token")
	}

	// Store refresh token in Redis (semi-stateful approach)
	redisKey := fmt.Sprintf("refresh_token:%s:%s", user.ID.String(), refreshToken)
	if err := s.redis.Set(s.ctx, redisKey, "valid", 7*24*time.Hour).Err(); err != nil {
		return "", "", nil, errors.New("failed to store refresh token")
	}

	// Clear password before returning
	user.Password = ""
	return accessToken, refreshToken, user, nil
}

func (s *authService) RefreshToken(refreshToken string) (string, string, error) {
	// Validate refresh token
	userID, err := utils.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	// Check if refresh token exists in Redis
	redisKey := fmt.Sprintf("refresh_token:%s:%s", userID.String(), refreshToken)
	exists, err := s.redis.Exists(s.ctx, redisKey).Result()
	if err != nil || exists == 0 {
		return "", "", errors.New("refresh token not found or expired")
	}

	// Get user
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	if !user.IsActive {
		return "", "", errors.New("account is disabled")
	}

	// Generate new tokens
	newAccessToken, err := utils.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return "", "", errors.New("failed to generate access token")
	}

	newRefreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", errors.New("failed to generate refresh token")
	}

	// Delete old refresh token from Redis
	s.redis.Del(s.ctx, redisKey)

	// Store new refresh token in Redis
	newRedisKey := fmt.Sprintf("refresh_token:%s:%s", userID.String(), newRefreshToken)
	if err := s.redis.Set(s.ctx, newRedisKey, "valid", 7*24*time.Hour).Err(); err != nil {
		return "", "", errors.New("failed to store refresh token")
	}

	return newAccessToken, newRefreshToken, nil
}

func (s *authService) Logout(userID uuid.UUID, refreshToken string) error {
	// Delete refresh token from Redis
	redisKey := fmt.Sprintf("refresh_token:%s:%s", userID.String(), refreshToken)
	return s.redis.Del(s.ctx, redisKey).Err()
}

func (s *authService) ValidateToken(tokenString string) (*utils.JWTClaims, error) {
	return utils.ValidateToken(tokenString)
}

func (s *authService) GetUserByID(userID uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	user.Password = ""
	return user, nil
}

func (s *authService) UpdateProfile(userID uuid.UUID, name, phone string) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if name != "" {
		user.Name = name
	}
	if phone != "" {
		user.Phone = phone
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, errors.New("failed to update profile")
	}

	user.Password = ""
	return user, nil
}
//@service:auth-implementation-end
