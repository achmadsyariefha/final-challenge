package controllers

import (
	"final-challenge/databases"
	"final-challenge/dto"
	"final-challenge/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetUser(c *gin.Context) {
	userData := c.MustGet("userData").(map[string]any)
	log.Println(userData)
	userIDString := userData["user_id"].(float64)
	userID := uint(userIDString)

	db := databases.GetDB()
	user := &models.User{}
	if err := db.First(user, userID).Error; err != nil {
		if gorm.ErrRecordNotFound == err {
			c.JSON(http.StatusNotFound, dto.BaseResponseError{
				Success: false,
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "User found",
		Data: dto.UserResponse{
			ID:    user.ID,
			Email: user.Email,
			Username: user.Username,
			Age: user.Age,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	})
}

func UpdateUser(c *gin.Context) {
	userData := c.MustGet("user").(map[string]any)
	log.Println(userData)
	userIDString := userData["user_id"].(float64)
	userID := uint(userIDString)

	db := databases.GetDB()
	user := &models.User{}
	if err := db.First(user, userID).Error; err != nil {
		if gorm.ErrRecordNotFound == err {
			c.JSON(http.StatusNotFound, dto.BaseResponseError{
				Success: false,
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	user.Username = req.Username
	user.Email = req.Email

	if err := db.Save(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "User updated successfully",
		Data: dto.UpdateUserResponse{
			ID:    user.ID,
			Email: user.Email,
			Username: user.Username,
			Age: user.Age,
			UpdatedAt: user.UpdatedAt,
		},
	})
}

func DeleteUser(c *gin.Context) {
	userData := c.MustGet("user").(map[string]any)
	log.Println(userData)
	userIDString := userData["user_id"].(float64)
	userID := uint(userIDString)

	db := databases.GetDB()
	user := &models.User{}
	if err := db.First(user, userID).Error; err != nil {
		if gorm.ErrRecordNotFound == err {
			c.JSON(http.StatusNotFound, dto.BaseResponseError{
				Success: false,
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	if err := db.Delete(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "User deleted successfully",
	})
}