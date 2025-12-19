package dto

import "time"

type PhotoRequest struct {
	Title    string `json:"title" binding:"required" example:"My Photo"`
	Caption  string `json:"caption" binding:"required" example:"My Caption"`
	PhotoURL string `json:"photo_url" binding:"required, url" example:"https://example.com/photo.jpg"`
}

type PhotoResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Caption   string    `json:"caption"`
	PhotoURL  string    `json:"photo_url"`
	UserID    uint      `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}
