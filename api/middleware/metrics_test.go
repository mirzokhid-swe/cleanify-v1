package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// metricsRouter: Metrics eng tashqarida, Recovery uning ichida (api.go dagi tartib).
func metricsRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Metrics(), gin.Recovery())
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/orders/:id", func(c *gin.Context) { c.Status(http.StatusCreated) })
	r.GET("/slow", func(c *gin.Context) {
		time.Sleep(20 * time.Millisecond)
		c.Status(http.StatusOK)
	})
	r.GET("/boom", func(c *gin.Context) { panic("boom") })
	return r
}

func metricsBody(r *gin.Engine) string {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	return w.Body.String()
}

func hit(r *gin.Engine, method, url string) {
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, url, nil))
}

func TestMetricsCountsByRouteTemplate(t *testing.T) {
	r := metricsRouter()
	hit(r, "GET", "/orders/111")
	hit(r, "GET", "/orders/222")

	// Yo'lda id emas, shablon turadi: aks holda har id yangi metrika bo'lib ketadi.
	want := `http_requests_total{method="GET",path="/orders/:id",status="201"} 2`
	if body := metricsBody(r); !strings.Contains(body, want) {
		t.Fatalf("kutilgan qator yo'q: %s\n%s", want, body)
	}
}

func TestMetricsUnmatchedRoute(t *testing.T) {
	r := metricsRouter()
	hit(r, "GET", "/no-such-page-12345")

	want := `http_requests_total{method="GET",path="unmatched",status="404"} 1`
	if body := metricsBody(r); !strings.Contains(body, want) {
		t.Fatalf("kutilgan qator yo'q: %s\n%s", want, body)
	}
}

func TestMetricsPanicIsCountedAs500(t *testing.T) {
	r := metricsRouter()
	hit(r, "GET", "/boom")

	want := `http_requests_total{method="GET",path="/boom",status="500"} 1`
	if body := metricsBody(r); !strings.Contains(body, want) {
		t.Fatalf("kutilgan qator yo'q: %s\n%s", want, body)
	}
}

func TestMetricsRecordsDuration(t *testing.T) {
	r := metricsRouter()
	hit(r, "GET", "/slow")

	body := metricsBody(r)
	if !strings.Contains(body, `http_request_duration_seconds_count{method="GET",path="/slow"} 1`) {
		t.Fatalf("davomiylik soni yo'q:\n%s", body)
	}
	// 20 ms kutildi, shuning uchun 10 ms li chelakka tushmagan bo'lishi kerak.
	if !strings.Contains(body, `http_request_duration_seconds_bucket{method="GET",path="/slow",le="0.01"} 0`) {
		t.Fatalf("0.01 chelagi 0 bo'lishi kerak:\n%s", body)
	}
}

func TestMetricsDoesNotCountItself(t *testing.T) {
	r := metricsRouter()
	metricsBody(r)

	if body := metricsBody(r); strings.Contains(body, `path="/metrics"`) {
		t.Fatalf("/metrics o'zini sanamasligi kerak:\n%s", body)
	}
}
