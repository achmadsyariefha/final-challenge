package dto

import "time"

type CreateCommentRequest struct {
	Comment string `json:"comment" binding:"required"`
}

type UpdateCommentRequest struct {
	Comment string `json:"comment" binding:"required"`
}

type CommentResponse struct {
	ID        uint      `json:"id"`
	Comment   string    `json:"comment"`
	PhotoID   uint      `json:"photo_id"`
	UserID    uint      `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}