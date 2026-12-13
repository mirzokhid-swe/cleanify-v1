package postgres

import (
	"bw-erp/models"
	"fmt"
	"testing"
	"time"
)

func TestClientEventInsert(t *testing.T) {
	db := testDB(t)
	t.Cleanup(func() { db.Close() })
	w := &ClientEventWriter{db: db}

	session := fmt.Sprintf("test-session-%d", time.Now().UnixNano())
	t.Cleanup(func() { db.Exec(`delete from client_events where session_id = $1`, session) })

	uid := int64(8)
	w.Insert([]models.ClientEvent{
		{SessionID: session, UserID: &uid, IP: "1.2.3.4", Type: "keyboard", Page: "/orders", Data: `{"open":true}`, At: time.Now()},
		{SessionID: session, Type: "click", Target: "Saqlash", Data: "{}", At: time.Now()},
	})

	var rows []struct {
		UserID *int64 `db:"user_id"`
		Type   string
		Open   *bool `db:"open"`
		Same   bool  `db:"same"`
	}
	err := db.Select(&rows, `select user_id, type, (data->>'open')::bool as open, created_at = updated_at as same
		from client_events where session_id = $1 order by id`, session)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if len(rows) != 2 || rows[0].UserID == nil || *rows[0].UserID != 8 || rows[0].Open == nil || !*rows[0].Open || rows[1].UserID != nil || !rows[0].Same {
		t.Fatalf("rows: %+v", rows)
	}
}
