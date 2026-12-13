package postgres

import (
	"bw-erp/models"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	requestLogQueue     = 10000
	requestLogBatch     = 200
	requestLogFlushEach = 2 * time.Second
	requestLogKeepDays  = 90
)

// RequestLogWriter so'rov loglarini xotirada yig'ib, bazaga paketlab yozadi.
// Add so'rovni hech qachon kutdirmaydi: navbat to'lsa log tashlab yuboriladi.
type RequestLogWriter struct {
	db    *sqlx.DB
	queue chan models.RequestLog
}

func NewRequestLogWriter(db *sqlx.DB) *RequestLogWriter {
	w := &RequestLogWriter{db: db, queue: make(chan models.RequestLog, requestLogQueue)}
	go w.run()
	return w
}

func (w *RequestLogWriter) Add(l models.RequestLog) {
	select {
	case w.queue <- l:
	default:
		log.Println("[request-log] navbat to'la, log tashlandi")
	}
}

func (w *RequestLogWriter) run() {
	batch := make([]models.RequestLog, 0, requestLogBatch)
	flush := time.NewTicker(requestLogFlushEach)
	clean := time.NewTicker(24 * time.Hour)
	for {
		select {
		case l := <-w.queue:
			batch = append(batch, l)
			if len(batch) >= requestLogBatch {
				w.Insert(batch)
				batch = batch[:0]
			}
		case <-flush.C:
			if len(batch) > 0 {
				w.Insert(batch)
				batch = batch[:0]
			}
		case <-clean.C:
			w.db.Exec(`delete from request_logs where created_at < now() - ($1 || ' days')::interval`, requestLogKeepDays)
		}
	}
}

func (w *RequestLogWriter) Insert(batch []models.RequestLog) {
	tx, err := w.db.Beginx()
	if err != nil {
		log.Println("[request-log] tx:", err)
		return
	}
	for _, l := range batch {
		_, err = tx.Exec(`
			insert into request_logs (service, session_id, ip, user_id, company_id, method, endpoint, path, query,
				request_body, status, duration_ms, response_size, error_body, user_agent, referer,
				created_at, updated_at)
			values ($1,$17,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$16)`,
			l.Service, l.IP, l.UserID, l.CompanyID, l.Method, l.Endpoint, l.Path, l.Query,
			l.RequestBody, l.Status, l.DurationMs, l.ResponseSize, l.ErrorBody, l.UserAgent, l.Referer,
			l.CreatedAt, l.SessionID)
		if err != nil {
			tx.Rollback()
			log.Println("[request-log] insert:", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		log.Println("[request-log] commit:", err)
	}
}
