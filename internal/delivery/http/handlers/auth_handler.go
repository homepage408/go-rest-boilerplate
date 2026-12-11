package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/homepage408/go-rest-boilerplate/config"
	req "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto"
	response "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/dto/response"
	"github.com/homepage408/go-rest-boilerplate/internal/delivery/http/validator"
	validation "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/validator"
	authUsecase "github.com/homepage408/go-rest-boilerplate/internal/usecase"
)

type AuthHandler struct {
	AuthUsecase authUsecase.AuthUsecase
	validator   *validator.Validator
	Config      *config.Config
}

func NewAuthHandler(u authUsecase.AuthUsecase, valid *validator.Validator, cfg *config.Config) AuthHandler {
	return AuthHandler{
		AuthUsecase: u,
		validator:   valid,
		Config:      cfg,
	}
}

func (h *AuthHandler) setRefreshTokenCookie(c *gin.Context, token string) {
	maxAge := int(h.Config.Token.JWTRefreshExpiry.Seconds())
	c.SetCookie("__Host-refresh_token", token, int(maxAge), "/", "", true, true)
}

func (h *AuthHandler) Login(c *gin.Context) {

	var jsonLoginReq req.LoginRequest
	if err := c.ShouldBindJSON(&jsonLoginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.validator.Validate(jsonLoginReq); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Success: false,
			Message: "Validation failed",
			Errors:  validation.FormatErrors(err),
		})
		return
	}

	// usecase
	data, err := h.AuthUsecase.Login(c, jsonLoginReq)
	if err != nil {
		c.JSON(http.StatusOK, response.ErrorResponse{
			Success: false,
			Message: "Errorr",
			Errors:  validation.FormatErrors(err),
		})
		return
	}

	// set cookie
	h.setRefreshTokenCookie(c, data.RefreshToken)

	// hilangin refresh token
	data.RefreshToken = ""
	c.JSON(http.StatusOK, response.SuccessResponse[any]{
		Success: true,
		Message: "Success",
		Data:    data,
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
