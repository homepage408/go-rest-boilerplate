package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/homepage408/go-rest-boilerplate/config"
	dto "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto"
	infrastructure "github.com/homepage408/go-rest-boilerplate/internal/infrastructure"
	authRepo "github.com/homepage408/go-rest-boilerplate/internal/repository"
	db "github.com/homepage408/go-rest-boilerplate/internal/repository/postgres"
	psswd "github.com/homepage408/go-rest-boilerplate/pkg/password"
	"github.com/jackc/pgx/v5"
)

type AuthUsecase struct {
	AuthRepository authRepo.AuthRepository
	Config         config.Config
}

func NewAuthUSecase(r authRepo.AuthRepository, cfg *config.Config) AuthUsecase {
	return AuthUsecase{
		AuthRepository: r,
		Config:         *cfg,
	}
}

func (u *AuthUsecase) Login(ctx context.Context, params dto.LoginRequest) (dto.LoginResponse, error) {
	var (
		response  dto.LoginResponse
		sessionID uuid.UUID
	)

	// check user by email
	user, err := u.AuthRepository.GetUserByEmail(ctx, strings.ToLower(params.Email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response, fmt.Errorf("user not found: %w", err)
		} else {
			return response, fmt.Errorf("failed to get user by email: %w", err)
		}
	}

	userPswdHash, err := psswd.HashPassword(params.Password)
	if err != nil {
		return response, fmt.Errorf("failed to hash password: %w", err)
	}
	// password validation
	_, err = psswd.VerifyPassword(user.PasswordHash, userPswdHash)
	if err != nil {
		return response, fmt.Errorf("invalid password: %w", err)
	}

	// create token
	jwt := infrastructure.JWT{
		SecretKey:           u.Config.Token.JWTSecret,
		ExpiresAccessToken:  u.Config.Token.JWTExpiry,
		ExpiresRefreshToken: u.Config.Token.JWTRefreshExpiry,
	}

	accessToken, err := jwt.GenerateAccessToken(user.ID.String(), sessionID.String())
	if err != nil {
		return response, fmt.Errorf("failed to generate access token: %w", err)
	}
	refreshToken, err := jwt.GenerateRefreshToken(user.ID.String(), sessionID.String())
	if err != nil {
		return response, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	response = dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(jwt.ExpiresAccessToken.Seconds()),
		User: dto.User{
			ID:            user.ID.String(),
			Name:          user.FullName,
			Email:         user.Email,
			EmailVerified: user.EmailVerifiedAt.Valid,
		},
	}

	return response, nil
}

func (u *AuthUsecase) Register(ctx context.Context, params dto.RegisterUser) (dto.RegisterUserRow, error) {
	var (
		data dto.RegisterUserRow
	)
	_, err := u.AuthRepository.GetUserByEmail(ctx, strings.ToLower(params.Email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// free to proses

			params.Email = strings.ToLower(params.Email)
			hashedPassword, err := psswd.HashPassword(params.Password)
			if err != nil {
				return data, err
			}
			// create user
			dbData, err := u.AuthRepository.CreateUser(ctx, db.CreateUserParams{
				FullName:     params.Name,
				Email:        params.Email,
				PasswordHash: hashedPassword,
			})
			if err != nil {
				return data, err
			}

			data = dto.RegisterUserRow{
				FullName:  dbData.FullName,
				Email:     dbData.Email,
				CreatedAt: dbData.CreatedAt,
			}

			return data, nil
		} else {
			return data, fmt.Errorf("failed to get user by email: %w", err)
		}
	} else {
		return data, fmt.Errorf("email already exist: %w", err)
	}
}
