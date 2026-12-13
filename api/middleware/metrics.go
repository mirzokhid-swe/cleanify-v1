package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "http_requests_total",
	Help: "Barcha so'rovlar: method, yo'l shabloni, status",
}, []string{"method", "path", "status"})

var requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Help:    "So'rovning bajarilish vaqti",
	Buckets: []float64{.01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10, 30},
}, []string{"method", "path"})

// Metrics har so'rovning sonini, statusini va davomiyligini yozadi.
// Yo'l sifatida c.FullPath() (masalan /api/v1/orders/:id) olinadi, haqiqiy URL emas:
// aks holda har id yangi metrika bo'lib, Prometheus'ni to'ldirib yuboradi.
// api.go da gin.Recovery() dan oldin turishi kerak: panic ham 500 bo'lib sanaladi.
func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		path := c.FullPath()
		if path == "/metrics" {
			return
		}
		if path == "" {
			path = "unmatched"
		}
		requestsTotal.WithLabelValues(c.Request.Method, path, strconv.Itoa(c.Writer.Status())).Inc()
		requestDuration.WithLabelValues(c.Request.Method, path).Observe(time.Since(start).Seconds())
	}
}
