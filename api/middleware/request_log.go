package middleware

import (
	"bw-erp/models"
	"bw-erp/pkg/utils"
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Har so'rov (metrics va OPTIONS dan tashqari) add funksiyasiga beriladi; u yerdan
// request_logs jadvaliga asinxron yoziladi. So'rovni sekinlashtirmaydi.
// api.go da gin.Recovery() dan oldin turishi kerak: panic ham 500 bo'lib yoziladi.

const (
	requestLogMaxRead = 64 << 10 // shundan katta tanani o'qimaymiz
	requestLogMaxBody = 16 << 10 // bazaga shuncha belgi yoziladi
)

var secretJSONRe = regexp.MustCompile(`(?i)("[^"]*(password|token|secret|code|otp)[^"]*"\s*:\s*)("[^"]*"|\d+)`)
var secretFormRe = regexp.MustCompile(`(?i)((?:^|[&?])[^=&]*(?:password|token|secret|code|otp)[^=&]*=)[^&]*`)

func maskSecrets(s string) string {
	s = secretJSONRe.ReplaceAllString(s, `$1"***"`)
	return secretFormRe.ReplaceAllString(s, `${1}***`)
}

func RequestLog(service string, add func(models.RequestLog)) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" || c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		var body string
		contentType := c.Request.Header.Get("Content-Type")
		switch {
		case strings.HasPrefix(contentType, "multipart/"):
			body = "[multipart]"
		case c.Request.Body != nil && c.Request.ContentLength > requestLogMaxRead:
			body = "[too large]"
		case c.Request.Body != nil && c.Request.ContentLength > 0:
			raw, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewReader(raw))
			body = maskSecrets(string(raw))
			if len(body) > requestLogMaxBody {
				body = body[:requestLogMaxBody] + "…"
			}
		}

		w := &captureWriter{ResponseWriter: c.Writer}
		c.Writer = w
		start := time.Now()
		c.Next()

		l := models.RequestLog{
			Service:      service,
			SessionID:    c.GetHeader("X-Session-Id"),
			IP:           c.ClientIP(),
			CompanyID:    c.Query("company_id"),
			Method:       c.Request.Method,
			Endpoint:     c.FullPath(),
			Path:         c.Request.URL.Path,
			Query:        maskSecrets(c.Request.URL.RawQuery),
			RequestBody:  body,
			Status:       c.Writer.Status(),
			DurationMs:   time.Since(start).Milliseconds(),
			ResponseSize: c.Writer.Size(),
			UserAgent:    c.Request.UserAgent(),
			Referer:      c.Request.Referer(),
			CreatedAt:    start,
		}
		if l.Endpoint == "" {
			l.Endpoint = "unmatched"
		}
		if l.Status >= 400 {
			l.ErrorBody = strings.TrimSpace(w.buf.String())
		}
		if l.ResponseSize < 0 {
			l.ResponseSize = 0
		}

		if v, ok := c.Get("user"); ok {
			if u, ok := v.(models.User); ok {
				l.UserID = &u.ID
			}
		} else if jwt, err := utils.ExtractTokenID(c); err == nil {
			// Faqat AuthMiddleware li yo'llarda "user" yo'q; tokendan olamiz.
			l.UserID = &jwt.UserID
		}
		if l.CompanyID == "" && len(body) > 0 && body[0] == '{' {
			var b struct {
				CompanyID string `json:"company_id"`
			}
			if json.Unmarshal([]byte(body), &b) == nil {
				l.CompanyID = b.CompanyID
			}
		}
		add(l)
	}
}
