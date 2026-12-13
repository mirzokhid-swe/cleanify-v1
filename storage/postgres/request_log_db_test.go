package postgres

import (
	"bw-erp/models"
	"fmt"
	"testing"
	"time"
)

func TestRequestLogInsert(t *testing.T) {
	db := testDB(t)
	t.Cleanup(func() { db.Close() })
	w := &RequestLogWriter{db: db}

	marker := fmt.Sprintf("/test-request-log-%d", time.Now().UnixNano())
	t.Cleanup(func() { db.Exec(`delete from request_logs where path = $1`, marker) })

	uid := int64(8)
	w.Insert([]models.RequestLog{
		{Service: "go", IP: "1.2.3.4", UserID: &uid, Method: "POST", Endpoint: "/x/:id", Path: marker,
			Query: "a=1", RequestBody: `{"a":1}`, Status: 500, DurationMs: 1234, CreatedAt: time.Now()},
		{Service: "go", Method: "GET", Endpoint: "/x", Path: marker, Status: 200, CreatedAt: time.Now()},
	})

	var rows []struct {
		UserID     *int64 `db:"user_id"`
		Status     int
		DurationMs int64 `db:"duration_ms"`
		Same       bool  `db:"same"`
	}
	err := db.Select(&rows, `select user_id, status, duration_ms, created_at = updated_at as same
		from request_logs where path = $1 order by id`, marker)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if len(rows) != 2 || rows[0].UserID == nil || *rows[0].UserID != 8 || rows[0].DurationMs != 1234 || rows[1].UserID != nil || !rows[0].Same {
		t.Fatalf("rows: %+v", rows)
	}
}
