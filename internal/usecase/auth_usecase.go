package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	dto "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto"
	authRepo "github.com/homepage408/go-rest-boilerplate/internal/repository"
	db "github.com/homepage408/go-rest-boilerplate/internal/repository/postgres"
	psswd "github.com/homepage408/go-rest-boilerplate/pkg/password"
	"github.com/jackc/pgx/v5"
)

type AuthUsecase struct {
	AuthRepository authRepo.AuthRepository
}

func NewAuthUSecase(r authRepo.AuthRepository) AuthUsecase {
	return AuthUsecase{
		AuthRepository: r,
	}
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
