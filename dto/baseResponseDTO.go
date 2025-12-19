package dto

type BaseResponseError struct {
	Success bool `json:"success"`
	Message string `json:"message"`
}

type BaseResponseSuccess struct {
	Success bool `json:"success"`
	Message string `json:"message"`
	Data any `json:"data"`
}