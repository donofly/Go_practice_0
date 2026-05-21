package service

import (
	"errors"
	"strategy-backend/internal/model"
	"strategy-backend/internal/pkg/hash"
	"strategy-backend/internal/pkg/jwt"
	"strategy-backend/internal/repository"

	"gorm.io/gorm"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret string
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(email, password string) (*model.User, error) {
	// 1. 確Email 是不是被註冊過了
	existingUser, err := s.userRepo.GetByEmail(email)
	if err == nil && existingUser != nil {
		return nil, errors.New("EMAIL_CONFLICT") 
	}

	// 2. 做個hash！
	hashedPassword, err := hash.HashPassword(password)
	if err != nil {
		return nil, err
	}

	newUser := &model.User{
		Email:    email,
		Password: hashedPassword,
	}

	// 3. 放進資料庫
	if err := s.userRepo.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}


func (s *AuthService) Login(email, password string) (string, error) {
	// 1. 依 Email 撈出使用者
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("INVALID_CREDENTIALS")
		}
		return "", err
	}

	// 2. 比對明文密碼與資料庫中的hash
	if !hash.CheckPasswordHash(password, user.Password) {
		return "", errors.New("INVALID_CREDENTIALS")
	}

	// 3. 驗證成功 給1hr的jwt
	token, err := jwt.GenerateToken(user.ID, s.jwtSecret)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) GetProfile(userID uint64) (*model.User, error) {
	return s.userRepo.GetByID(userID)
}