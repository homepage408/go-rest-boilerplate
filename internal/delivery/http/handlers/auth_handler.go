package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	req "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto"
	response "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto/response"
	"github.com/homepage408/go-rest-boilerplate/internal/delivery/http/validator"
	validation "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/validator"
	authUsecase "github.com/homepage408/go-rest-boilerplate/internal/usecase"
)

type AuthHandler struct {
	AuthUsecase authUsecase.AuthUsecase
	validator   *validator.Validator
}

func NewAuthHandler(u authUsecase.AuthUsecase, valid *validator.Validator) AuthHandler {
	return AuthHandler{
		AuthUsecase: u,
		validator:   valid,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {

	c.JSON(http.StatusOK, response.SuccessResponse[any]{
		Success: true,
		Message: "Success",
	})
}

func (h *AuthHandler) Register(c *gin.Context) {

	var jsonRegisterUser req.RegisterUser

	// requset json to struc
	if err := c.ShouldBindJSON(&jsonRegisterUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validator.Validate(jsonRegisterUser); err != nil {
		c.JSON(http.StatusOK, response.ErrorResponse{
			Success: false,
			Message: "Validation failed",
			Errors:  validation.FormatErrors(err),
		})
		return
	}

	// panggil ke usecase
	data, err := h.AuthUsecase.Register(c, jsonRegisterUser)
	if err != nil {
		c.JSON(http.StatusOK, response.ErrorResponse{
			Success: false,
			Message: "Errorr",
			Errors:  validation.FormatErrors(err),
		})
		return
	}

	// fmt.Println("Request JSon", jsonRegisterUser)

	c.JSON(http.StatusOK, response.SuccessResponse[any]{
		Success: true,
		Message: "Success to register",
		Data:    data,
	})
}
