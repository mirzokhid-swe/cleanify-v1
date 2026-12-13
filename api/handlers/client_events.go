package handlers

import (
	"bw-erp/api/http"
	"bw-erp/models"
	"bw-erp/pkg/utils"
	"encoding/json"
	nethttp "net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type clientEventsRequest struct {
	SessionID string `json:"session_id"`
	CompanyID string `json:"company_id"`
	Screen    string `json:"screen"`
	Events    []struct {
		Type   string          `json:"type"`
		Page   string          `json:"page"`
		Target string          `json:"target"`
		Value  string          `json:"value"`
		Data   json.RawMessage `json:"data"`
		At     time.Time       `json:"at"`
	} `json:"events"`
}

// ReportClientEvents: front foydalanuvchi harakatlarini paket qilib yuboradi.
// Token shart (route'da AuthMiddleware). Hech narsa mask qilinmaydi.
func (h *Handler) ReportClientEvents(c *gin.Context) {
	c.Request.Body = nethttp.MaxBytesReader(c.Writer, c.Request.Body, models.ClientEventsMaxBody)
	var req clientEventsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.handleResponse(c, http.BadRequest, err.Error())
		return
	}
	// Kim ekani tokendan olinadi (bodydagi user_id ga ishonilmaydi).
	var userID *int64
	if jwt, err := utils.ExtractTokenID(c); err == nil {
		userID = &jwt.UserID
	}
	var batch []models.ClientEvent
	for _, e := range req.Events {
		if e.Type == "" {
			continue
		}
		if len(batch) >= models.ClientEventsMaxEvents {
			break
		}
		ev := models.ClientEvent{
			SessionID: req.SessionID,
			CompanyID: req.CompanyID,
			IP:        c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
			UserID:    userID,
			Screen:    req.Screen,
			Type:      e.Type,
			Page:      e.Page,
			Target:    e.Target,
			Value:     e.Value,
			Data:      "{}",
			At:        e.At,
		}
		if len(e.Data) > 0 && string(e.Data) != "null" {
			ev.Data = string(e.Data)
		}
		if ev.At.IsZero() {
			ev.At = time.Now()
		}
		batch = append(batch, ev)
	}
	if len(batch) > 0 && h.ClientEventsAdd != nil {
		h.ClientEventsAdd(batch)
	}
	h.handleResponse(c, http.OK, "ok")
}
