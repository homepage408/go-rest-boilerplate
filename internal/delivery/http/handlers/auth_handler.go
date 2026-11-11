package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	response "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto/response"
	"github.com/homepage408/go-rest-boilerplate/internal/delivery/http/validator"
	authUsecase "github.com/homepage408/go-rest-boilerplate/internal/usecase"
)

type AuthHandler struct {
	AuthUsecase authUsecase.AuthUsecase
	validator   *validator.Validator
}

type dataResponse struct{}

func NewAuthHandler(u authUsecase.AuthUsecase, valid *validator.Validator) AuthHandler {
	return AuthHandler{
		AuthUsecase: u,
		validator:   valid,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {

	data := dataResponse{}

	c.JSON(http.StatusOK, response.SuccessResponse[dataResponse]{
		Success: true,
		Message: "Success",
		Data:    data,
	})
}

func (h *AuthHandler) Register(c *gin.Context) {

	c.JSON(http.StatusOK, response.SuccessResponse[dataResponse]{
		Success: true,
		Message: "Success",
	})
}
