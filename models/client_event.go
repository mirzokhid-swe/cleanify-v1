package models

import "time"

// Foydalanuvchi ilovada nima qilgani: front yuboradi, client_events jadvaliga yoziladi.
// Hech narsa mask qilinmaydi (kiritilgan qiymatlar ham boricha yoziladi).
type ClientEvent struct {
	SessionID string
	UserID    *int64
	CompanyID string
	IP        string
	UserAgent string
	Screen    string // "390x844"
	Type      string // nav, click, input, focus, blur, keyboard, api, error, visibility ...
	Page      string // sahifa yo'li
	Target    string // element: tugma matni, maydon nomi
	Value     string
	Data      string // qo'shimcha JSON: {"kb":true,"btn_bottom":900,"vh":520}
	At        time.Time
}

const (
	ClientEventsMaxBody   = 512 << 10
	ClientEventsMaxEvents = 500
)
