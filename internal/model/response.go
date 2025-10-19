package model

import "github.com/gin-gonic/gin"

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// 유틸 함수: 성공 응답 생성
func NewSuccess(message string, data interface{}) Response {
	return Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// 유틸 함수: 에러 응답 생성
func NewError(message string, err error) Response {
	return Response{
		Success: false,
		Message: message,
		Data: gin.H{
			"error": err.Error(),
		},
	}
}
