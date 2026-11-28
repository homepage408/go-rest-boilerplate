package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	dto "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto"
	authRepo "github.com/homepage408/go-rest-boilerplate/internal/repository"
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

func (u *AuthUsecase) Register(ctx context.Context, params dto.RegisterUser) error {
	// check email apakah sudah ada di database atau belm
	data, err := u.AuthRepository.GetUserByEmail(ctx, strings.ToLower(params.Email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// free to proses

		} else {
			fmt.Println("Sini masuk")
			return err
		}
	} else {
		fmt.Println("Masuk paliiing bawah")
		return err
	}

	fmt.Println("Data ", data)
	return nil
}
