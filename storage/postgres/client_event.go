package postgres

import (
	"bw-erp/models"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	clientEventQueue    = 1000 // paketlar soni
	clientEventKeepDays = 90
)

// ClientEventWriter front voqealarini bazaga yozadi. Add so'rovni kutdirmaydi:
// navbat to'lsa paket tashlab yuboriladi.
type ClientEventWriter struct {
	db    *sqlx.DB
	queue chan []models.ClientEvent
}

func NewClientEventWriter(db *sqlx.DB) *ClientEventWriter {
	w := &ClientEventWriter{db: db, queue: make(chan []models.ClientEvent, clientEventQueue)}
	go w.run()
	return w
}

func (w *ClientEventWriter) Add(batch []models.ClientEvent) {
	select {
	case w.queue <- batch:
	default:
		log.Println("[client-events] navbat to'la, paket tashlandi")
	}
}

func (w *ClientEventWriter) run() {
	clean := time.NewTicker(24 * time.Hour)
	for {
		select {
		case batch := <-w.queue:
			w.Insert(batch)
		case <-clean.C:
			w.db.Exec(`delete from client_events where at < now() - ($1 || ' days')::interval`, clientEventKeepDays)
		}
	}
}

func (w *ClientEventWriter) Insert(batch []models.ClientEvent) {
	tx, err := w.db.Beginx()
	if err != nil {
		log.Println("[client-events] tx:", err)
		return
	}
	for _, e := range batch {
		_, err = tx.Exec(`
			insert into client_events (session_id, user_id, company_id, ip, user_agent, screen,
				type, page, target, value, data, at, created_at, updated_at)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11::jsonb,$12,now(),now())`,
			e.SessionID, e.UserID, e.CompanyID, e.IP, e.UserAgent, e.Screen,
			e.Type, e.Page, e.Target, e.Value, e.Data, e.At)
		if err != nil {
			tx.Rollback()
			log.Println("[client-events] insert:", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		log.Println("[client-events] commit:", err)
	}
}
