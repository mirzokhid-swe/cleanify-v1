package middleware

import (
	"bw-erp/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func requestLogRouter(got *[]models.RequestLog) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestLog("test", func(l models.RequestLog) { *got = append(*got, l) }))
	r.GET("/orders/:id", func(c *gin.Context) {
		c.Set("user", models.User{ID: 8})
		c.String(http.StatusOK, "ok")
	})
	r.POST("/login", func(c *gin.Context) { c.String(http.StatusBadRequest, `{"error":"bad"}`) })
	r.GET("/metrics", func(c *gin.Context) { c.Status(200) })
	r.GET("/slow", func(c *gin.Context) { time.Sleep(20 * time.Millisecond) })
	return r
}

func TestRequestLogFields(t *testing.T) {
	var got []models.RequestLog
	r := requestLogRouter(&got)
	req := httptest.NewRequest("GET", "/orders/42?company_id=abc&page=2", nil)
	req.RemoteAddr = "1.2.3.4:5555"
	req.Header.Set("User-Agent", "UA-test")
	r.ServeHTTP(httptest.NewRecorder(), req)

	if len(got) != 1 {
		t.Fatalf("got %d logs, want 1", len(got))
	}
	l := got[0]
	if l.Method != "GET" || l.Endpoint != "/orders/:id" || l.Path != "/orders/42" {
		t.Fatalf("method/endpoint/path: %+v", l)
	}
	if l.Query != "company_id=abc&page=2" || l.CompanyID != "abc" {
		t.Fatalf("query/company: %q %q", l.Query, l.CompanyID)
	}
	if l.IP != "1.2.3.4" || l.UserAgent != "UA-test" || l.Service != "test" {
		t.Fatalf("ip/ua/service: %+v", l)
	}
	if l.UserID == nil || *l.UserID != 8 {
		t.Fatalf("user id: %v", l.UserID)
	}
	if l.Status != 200 || l.ResponseSize != 2 || l.ErrorBody != "" {
		t.Fatalf("status/size/error: %+v", l)
	}
	if l.CreatedAt.IsZero() {
		t.Fatal("created_at empty")
	}
}

func TestRequestLogBodyMaskedAndErrorBody(t *testing.T) {
	var got []models.RequestLog
	r := requestLogRouter(&got)
	body := `{"phone":"998901234567","password":"secret123","code":"654321"}`
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/login", strings.NewReader(body)))

	l := got[0]
	if strings.Contains(l.RequestBody, "secret123") || strings.Contains(l.RequestBody, "654321") {
		t.Fatalf("secret in body: %s", l.RequestBody)
	}
	if !strings.Contains(l.RequestBody, "998901234567") {
		t.Fatalf("phone lost: %s", l.RequestBody)
	}
	if l.Status != 400 || l.ErrorBody != `{"error":"bad"}` || l.UserID != nil {
		t.Fatalf("status/error/user: %+v", l)
	}
}

func TestRequestLogSkipsMetricsAndOptions(t *testing.T) {
	var got []models.RequestLog
	r := requestLogRouter(&got)
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/metrics", nil))
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("OPTIONS", "/orders/1", nil))
	if len(got) != 0 {
		t.Fatalf("got %d logs, want 0", len(got))
	}
}

func TestRequestLogDuration(t *testing.T) {
	var got []models.RequestLog
	r := requestLogRouter(&got)
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/slow", nil))
	if got[0].DurationMs < 20 {
		t.Fatalf("duration %dms, want >= 20", got[0].DurationMs)
	}
}

func TestRequestLogMultipartBodyNotStored(t *testing.T) {
	var got []models.RequestLog
	r := requestLogRouter(&got)
	req := httptest.NewRequest("POST", "/login", strings.NewReader("--x\r\nfile bytes\r\n--x--"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	r.ServeHTTP(httptest.NewRecorder(), req)
	if got[0].RequestBody != "[multipart]" {
		t.Fatalf("body: %q", got[0].RequestBody)
	}
}

func TestRequestLogSessionID(t *testing.T) {
	var got models.RequestLog
	r := gin.New()
	r.Use(RequestLog("go", func(l models.RequestLog) { got = l }))
	r.GET("/x", func(c *gin.Context) { c.String(200, "ok") })
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("X-Session-Id", "sess-1")
	r.ServeHTTP(httptest.NewRecorder(), req)
	if got.SessionID != "sess-1" {
		t.Fatalf("session_id: %q", got.SessionID)
	}
}
