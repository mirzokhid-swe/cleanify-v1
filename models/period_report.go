package models

import (
	"errors"
	"time"
)

// Davr hisoboti (cleanify-docs/implementation/davr-hisoboti.md).
// Sanalar yyyy-MM-dd, ikkala chegara ham kiradi. Oldingi davrni front hisoblaydi.
type PeriodReportRequest struct {
	CompanyID string `form:"company_id" binding:"required"`
	From      string `form:"from"`
	To        string `form:"to"`
	PrevFrom  string `form:"prev_from"`
	PrevTo    string `form:"prev_to"`
}

// ValidatePeriodReport: to'rtta sana yyyy-MM-dd, boshi oxiridan keyin emas,
// davr 366 kundan uzun emas.
func ValidatePeriodReport(r PeriodReportRequest) error {
	from, err1 := time.Parse("2006-01-02", r.From)
	to, err2 := time.Parse("2006-01-02", r.To)
	prevFrom, err3 := time.Parse("2006-01-02", r.PrevFrom)
	prevTo, err4 := time.Parse("2006-01-02", r.PrevTo)
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return errors.New("sana noto'g'ri")
	}
	if from.After(to) || prevFrom.After(prevTo) {
		return errors.New("davr boshi oxiridan keyin")
	}
	if int(to.Sub(from).Hours()/24)+1 > 366 {
		return errors.New("davr 366 kundan uzun")
	}
	return nil
}

type PeriodReport struct {
	Washed   PeriodWashed       `json:"washed"`
	Money    PeriodMoney        `json:"money"`
	Expenses []PeriodExpenseRow `json:"expenses"`
	Speed    PeriodSpeed        `json:"speed"`
	Now      []PeriodNowRow     `json:"now"`
	Clients  PeriodClients      `json:"clients"`
	Months   []PeriodMonthRow   `json:"months"`
}

type PeriodWashed struct {
	M2     float64         `json:"m2"`
	Orders int             `json:"orders"`
	Items  int             `json:"items"`
	PrevM2 float64         `json:"prev_m2"`
	ByType []PeriodTypeRow `json:"by_type"`
	ByUser []PeriodUserRow `json:"by_user"`
}

type PeriodTypeRow struct {
	Name  string  `json:"name"`
	Unit  string  `json:"unit"`
	Count int     `json:"count"`
	Qty   float64 `json:"qty"`
}

type PeriodUserRow struct {
	UserID *int64  `json:"user_id"`
	Name   string  `json:"name"`
	Orders int     `json:"orders"`
	M2     float64 `json:"m2"`
}

type PeriodMoney struct {
	Income       float64 `json:"income"`
	PrevIncome   float64 `json:"prev_income"`
	Expense      float64 `json:"expense"`
	PrevExpense  float64 `json:"prev_expense"`
	UnpaidOrders int     `json:"unpaid_orders"`
	UnpaidAmount float64 `json:"unpaid_amount"`
	AvgCheck     float64 `json:"avg_check"`
}

type PeriodExpenseRow struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

// Mediana, sekundlarda; ma'lumot bo'lmasa null.
type PeriodSpeed struct {
	PickupSec  *float64 `json:"pickup_sec"`
	WashSec    *float64 `json:"wash_sec"`
	DeliverSec *float64 `json:"deliver_sec"`
	TotalSec   *float64 `json:"total_sec"`
}

type PeriodNowRow struct {
	Number     int    `json:"number"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	Count      int    `json:"count"`
	OldestDays int    `json:"oldest_days"`
}

type PeriodClients struct {
	Orders    int `json:"orders"`
	Returning int `json:"returning"`
}

type PeriodMonthRow struct {
	Month  string  `json:"month"`
	Income float64 `json:"income"`
	M2     float64 `json:"m2"`
}

// NewPeriodReport: bo'sh ro'yxatlar JSON'da null emas, [] bo'lsin.
func NewPeriodReport() PeriodReport {
	return PeriodReport{
		Washed:   PeriodWashed{ByType: []PeriodTypeRow{}, ByUser: []PeriodUserRow{}},
		Expenses: []PeriodExpenseRow{},
		Now:      []PeriodNowRow{},
		Months:   []PeriodMonthRow{},
	}
}
