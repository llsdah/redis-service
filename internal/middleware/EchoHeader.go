package middleware

import (
	"log"
	"net/http"
	"redis-service/internal/config"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// X-Fw-Header 에코 및 TCIDSRNO +1, BizSrvcCd 컨텍스트 저장
// - headerName(empty/none)이면 스킵
// - 값이 empty/none/null이면 스킵
func EchoHeader() gin.HandlerFunc {
	return func(c *gin.Context) {

		headerName := strings.TrimSpace(config.AppConfig.Application.HeaderName)
		sessionIDHeaderName := strings.TrimSpace(config.AppConfig.Application.SessionIDHeaderName)
		if sessionIDHeaderName == "" {
			sessionIDHeaderName = "X-Fw-Session-Id"
		}

		if headerName == "" || strings.EqualFold(headerName, "none") {

			// 세션 ID도 에코(필터링)
			echoSessionID(c, sessionIDHeaderName)

			c.Next()
			return
		} else if strings.EqualFold(headerName, "X-Fw-Header") {
			// 요청에서 모든 X-Fw-Header 값을 받음(복수 가능)
			inVals := c.Request.Header.Values(headerName)

			// X-Fw-Header에서 BizSrvcCd 추출 및 검증
			if biz, ok := extractBizSrvcCd(inVals); !ok || strings.TrimSpace(biz) == "" || strings.EqualFold(biz, "null") {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"error": "BizSrvcCd is required in X-Fw-Header",
				})
				return
			} else {
				// BizSrvcCd = biz
				log.Printf("BizSrvcCd extracted from X-Fw-Header: %s", biz)
				c.Set("BizSrvcCd", biz) // 요청 컨텍스트에 저장
			}

			// 응답 헤더에 쓰기 전에 가공
			if len(inVals) > 0 {
				h := c.Writer.Header()
				h.Del("X-Fw-Header")
				for _, v := range inVals {
					h.Add("X-Fw-Header", bumpTCIDSRNO(v))
				}
			}

			// 세션 ID도 에코(필터링)
			echoSessionID(c, sessionIDHeaderName)

		}

		c.Next()
	}
}

func echoSessionID(c *gin.Context, header string) {
	vals := c.Request.Header.Values(header)
	if len(vals) == 0 {
		return
	}
	h := c.Writer.Header()
	h.Del(header)
	for _, v := range vals {
		s := strings.TrimSpace(v)
		if s == "" || strings.EqualFold(s, "none") {
			continue
		}
		h.Add(header, v)
	}
}

// "TCIDSRNO=00001" 같은 패턴을 찾아 +1 해주는 정규식
var reTCIDSRNO = regexp.MustCompile(`(?i)(\bTCIDSRNO=)(\d+)`)

// BizSrvcCd 추출용 정규식: "BizSrvcCd=VALUE" 형태(세미콜론/콤마/공백 전까지)
var reBizSrvcCd = regexp.MustCompile(`(?i)\bBizSrvcCd\s*=\s*([^;,\s]+)`)

// X-Fw-Header들에서 BizSrvcCd 값을 찾아 반환
func extractBizSrvcCd(headers []string) (string, bool) {
	for _, h := range headers {
		if m := reBizSrvcCd.FindStringSubmatch(h); len(m) == 2 {
			return m[1], true
		}
	}
	return "", false
}

// "TCIDSRNO=00001" -> "TCIDSRNO=00002" (자릿수 유지)
func bumpTCIDSRNO(s string) string {

	return reTCIDSRNO.ReplaceAllStringFunc(s, func(m string) string {
		sub := reTCIDSRNO.FindStringSubmatch(m)
		if len(sub) != 3 {
			return m
		}
		prefix, digits := sub[1], sub[2] // "TCIDSRNO=", "00001"
		n, err := strconv.Atoi(digits)
		if err != nil {
			return m
		}
		n++ // +1
		// 원래 자릿수 유지해서 zero-pad
		newDigits := strconv.FormatInt(int64(n), 10)
		if len(newDigits) < len(digits) {
			newDigits = digits[:len(digits)-len(newDigits)] + newDigits
		}
		return prefix + newDigits
	})
}
