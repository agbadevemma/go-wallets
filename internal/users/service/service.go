package service

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"github.com/yourusername/go-wallets/internal/auth"
	customError "github.com/yourusername/go-wallets/internal/errors"
	"github.com/yourusername/go-wallets/internal/users/model"
	userRepo "github.com/yourusername/go-wallets/internal/users/repository"
	walletModel "github.com/yourusername/go-wallets/internal/wallet/model"
	walletRepo "github.com/yourusername/go-wallets/internal/wallet/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
	GetProfile(ctx context.Context, id string) (*model.User, error)
	UpdateProfile(ctx context.Context, id string, req model.UpdateUserRequest) error
	Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error)
}

type userService struct {
	db         *sql.DB
	userRepo   userRepo.UserRepository
	walletRepo walletRepo.WalletRepository
}

func NewUserService(db *sql.DB, uRepo userRepo.UserRepository, wRepo walletRepo.WalletRepository) UserService {
	return &userService{db: db, userRepo: uRepo, walletRepo: wRepo}
}

func (s *userService) Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {
	// Check if the email already exists
	existingUser, _ := s.userRepo.FindByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, customError.NewAppError(http.StatusConflict, "EMAIL_ALREADY_REGISTERED", "this email already registered.")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, customError.ErrInternalServer
	}
	user := &model.User{
		Id:           uuid.New().String(),
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: string(passwordHash),
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, customError.ErrInternalServer
	}

	defer tx.Rollback() // Rollback the transaction if any error occurs

	if err := s.userRepo.CreateTx(ctx, tx, user); err != nil {
		return nil, customError.ErrInternalServer
	}

	wallet := &walletModel.Wallet{
		ID:       uuid.New().String(),
		UserID:   user.Id,
		Balance:  0.0,
		Currency: "USD",
		Status:   "active",
		Version:  1,
	}

	if err := s.walletRepo.CreateWalletTx(ctx, tx, wallet); err != nil {
		fmt.Printf("err: %v\n", err)

		return nil, customError.ErrInternalServer
	}

		if err := tx.Commit(); err != nil {
			return nil, customError.ErrInternalServer
		}

	return s.userRepo.GetByID(ctx, user.Id)
}

func (s *userService) GetProfile(ctx context.Context, id string) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, customError.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	}
	return user, nil
}

func (s *userService) UpdateProfile(ctx context.Context, id string, req model.UpdateUserRequest) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return customError.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	}
	user = &model.User{
		Id:       id,
		FullName: req.FullName,
	}
	err = s.userRepo.Update(ctx, user)
	if err != nil {
		return customError.ErrInternalServer
	}
	return nil
}

func (s *userService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, customError.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, customError.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid credentials")
	}

	accessToken, err := auth.GenerateToken(user.Id, user.Email, 15*time.Minute)
	if err != nil {
		return nil, customError.ErrInternalServer
	}
	refreshToken, err := auth.GenerateToken(user.Id, user.Email, 7*24*time.Hour)
	if err != nil {
		return nil, customError.ErrInternalServer
	}
	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
