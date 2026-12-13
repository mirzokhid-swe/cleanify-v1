package models

import "time"

// Har HTTP so'rovning izi: muammoni keyin aniqlash uchun request_logs jadvaliga yoziladi.
type RequestLog struct {
	Service      string // "go" yoki "laravel"
	SessionID    string // front X-Session-Id headeri; client_events bilan bog'laydi
	IP           string
	UserID       *int64
	CompanyID    string
	Method       string
	Endpoint     string // yo'l shabloni: /api/v1/orders/:id
	Path         string // haqiqiy yo'l: /api/v1/orders/42
	Query        string
	RequestBody  string
	Status       int
	DurationMs   int64
	ResponseSize int
	ErrorBody    string // status >= 400 bo'lsa javob boshi
	UserAgent    string
	Referer      string
	CreatedAt    time.Time
}
