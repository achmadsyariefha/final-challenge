package controllers

import (
	"final-challenge/databases"
	"final-challenge/dto"
	"final-challenge/helpers"
	"final-challenge/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req dto.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	db := databases.GetDB()
	user := &models.User{}
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, dto.BaseResponseError{
			Success: false,
			Message: "User not found",
		})
		return
	}

	if err := helpers.VerifyHash(req.Password, user.Password); err != nil {
		c.JSON(http.StatusUnauthorized, dto.BaseResponseError{
			Success: false,
			Message: "Invalid password",
		})
		return
	}

	token, err := helpers.GenerateToken(user.ID, user.Username, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "Login successful",
		Data: map[string]string{
			"token": token,
		},
	})
}

func Register(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	hashPassword, err := helpers.GenerateHash(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashPassword,
		Age: req.Age,
	}

	db := databases.GetDB()
	if err := db.Create(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "User created successfully",
		Data: dto.UserResponse{
			Age: user.Age,
			Email: user.Email,
			ID:    user.ID,
			Username: user.Username,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	})
}