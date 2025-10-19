package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// 공백 등 인코딩 안 된 문자가 있는 URL을 400으로 처리
func URLValidator() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.Request.RequestURI // 원본 URI
		// 급한 체크: 공백 존재
		if strings.Contains(raw, " ") {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "invalid URL: encode spaces as %20",
			})
			return
		}
		// RFC에 맞는지 정밀 파싱
		if _, err := url.ParseRequestURI(raw); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "invalid URL",
				"data":    err.Error(),
			})
			return
		}
		c.Next()
	}
}
