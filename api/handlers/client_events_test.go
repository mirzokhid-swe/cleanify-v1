package handlers

import (
	"bw-erp/models"
	"bw-erp/pkg/utils"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func testToken(t *testing.T) string {
	t.Setenv("API_SECRET", "test-secret")
	access, _, err := utils.GenerateToken("8", "998901234567")
	if err != nil {
		t.Fatal(err)
	}
	return access
}

func postClientEvents(t *testing.T, body string) (*httptest.ResponseRecorder, []models.ClientEvent) {
	gin.SetMode(gin.TestMode)
	var got []models.ClientEvent
	h := &Handler{ClientEventsAdd: func(b []models.ClientEvent) { got = b }}
	r := gin.New()
	r.POST("/client-events", h.ReportClientEvents)
	req := httptest.NewRequest("POST", "/client-events", strings.NewReader(body))
	req.Header.Set("User-Agent", "test-agent")
	req.Header.Set("Authorization", "Bearer "+testToken(t))
	req.RemoteAddr = "1.2.3.4:5555"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w, got
}

func TestReportClientEvents(t *testing.T) {
	w, got := postClientEvents(t, `{"session_id":"s1","company_id":"c1","screen":"390x844",
		"events":[
			{"type":"click","page":"/orders","target":"Saqlash","value":"","data":{"btn_bottom":900,"vh":520},"at":"2026-12-14T10:00:00Z"},
			{"type":"input","page":"/orders","target":"phone","value":"998901234567","at":"2026-12-14T10:00:01Z"},
			{"page":"/x"}
		]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if len(got) != 2 {
		t.Fatalf("type bo'sh voqea tashlanishi kerak, %d ta keldi", len(got))
	}
	e := got[0]
	if e.SessionID != "s1" || e.UserID == nil || *e.UserID != 8 || e.CompanyID != "c1" || e.Screen != "390x844" ||
		e.IP != "1.2.3.4" || e.UserAgent != "test-agent" || e.Type != "click" || e.Target != "Saqlash" || e.At.IsZero() {
		t.Fatalf("event: %+v", e)
	}
	if !strings.Contains(e.Data, `"btn_bottom":900`) {
		t.Fatalf("data: %q", e.Data)
	}
	if got[1].Value != "998901234567" || got[1].Data != "{}" {
		t.Fatalf("qiymat mask qilinmasligi, data bo'sh bo'lsa {} bo'lishi kerak: %+v", got[1])
	}
}

func TestReportClientEventsLimit(t *testing.T) {
	evs := strings.Repeat(`{"type":"click"},`, models.ClientEventsMaxEvents+50)
	_, got := postClientEvents(t, `{"session_id":"s3","events":[`+evs+`{"type":"click"}]}`)
	if len(got) != models.ClientEventsMaxEvents {
		t.Fatalf("%d ta voqea, chegara %d", len(got), models.ClientEventsMaxEvents)
	}
}

func TestReportClientEventsBadJSON(t *testing.T) {
	w, got := postClientEvents(t, `{bad`)
	if w.Code == http.StatusOK || got != nil {
		t.Fatalf("noto'g'ri JSON qabul qilinmasligi kerak: %d", w.Code)
	}
}
