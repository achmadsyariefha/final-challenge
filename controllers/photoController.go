package controllers

import (
	"errors"
	"final-challenge/databases"
	"final-challenge/dto"
	"final-challenge/models"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetPhotoUser(c *gin.Context) {
	db := databases.GetDB()
	photo := []models.Photo{}
	if err := db.Preload("User").Preload("Comment").Find(&photo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	var req []dto.PhotoResponse
	for _, v := range photo {
		req = append(req, dto.PhotoResponse{
			ID:        v.ID,
			Title:     v.Title,
			Caption:   v.Caption,
			PhotoURL:  v.PhotoURL,
			UserID:    v.UserID,
			CreatedAt: v.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "Photo retrieved successfully",
		Data: req,
	})
}

func CreatePhoto(c *gin.Context) {
	userData := c.MustGet("userData").(map[string]any)
	log.Println(userData)
	userIDString := userData["user_id"].(float64)
	userID := uint(userIDString)
	var req dto.PhotoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	photo := &models.Photo{
		Title:    req.Title,
		Caption:  req.Caption,
		PhotoURL: req.PhotoURL,
		UserID:   userID,
	}

	db := databases.GetDB()
	
	if err := db.Create(photo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "Photo created successfully",
		Data: dto.PhotoResponse{
			ID:        photo.ID,
			Title:     photo.Title,
			Caption:   photo.Caption,
			PhotoURL:  photo.PhotoURL,
			UserID:    photo.UserID,
			CreatedAt: photo.CreatedAt,
		},
	})
}

func UpdatePhotoById(c *gin.Context) {
	photoIDString := c.Param("id")
	photoID, err := strconv.Atoi(photoIDString)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}
	var req dto.PhotoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	db := databases.GetDB()
	photo := &models.Photo{}
	if err := db.First(&photo, photoID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.BaseResponseError{
				Success: false,
				Message: "Photo not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	updatedPhoto := &models.Photo{
		Title:    req.Title,
		Caption:  req.Caption,
		PhotoURL: req.PhotoURL,
	}

	if err := db.Model(&photo).Updates(updatedPhoto).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	if err := db.Preload("User").First(&photo, photoID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, dto.BaseResponseError{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.BaseResponseSuccess{
		Success: true,
		Message: "Photo updated successfully",
		Data: dto.PhotoResponse{
			ID:        photo.ID,
			Title:     photo.Title,
			Caption:   photo.Caption,
			PhotoURL:  photo.PhotoURL,
			UserID:    photo.UserID,
			CreatedAt: photo.CreatedAt,
		},
	})
}

func DeletePhoto(c *gin.Context) {

}
