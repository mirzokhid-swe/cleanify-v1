package postgres

import (
	"math"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
)

// Davr hisoboti testlari demo2Company da, 2001-yilda (real ma'lumot yo'q davr).

type reportStep struct {
	status int
	at     time.Time
	user   int64
}

// seedReportOrder: buyurtma (created, phone, status = oxirgi qadam), buyumlar
// {unit, price, width, height} va holat tarixi. Order id qaytadi.
func seedReportOrder(t *testing.T, db *sqlx.DB, created time.Time, phone string, steps []reportStep, items [][4]interface{}) int {
	t.Helper()
	status := 1
	if len(steps) > 0 {
		status = steps[len(steps)-1].status
	}
	var id int
	if err := db.QueryRow(`INSERT INTO orders (company_id, status, phone, created_at, updated_at) VALUES ($1, $2, $3, $4, $4) RETURNING id`,
		demo2Company, status, phone, created).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if _, err := db.Exec(`INSERT INTO order_items (order_id, type, unit, price, width, height) VALUES ($1, 'Test', $2, $3, $4, $5)`,
			id, it[0], it[1], it[2], it[3]); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range steps {
		var user interface{}
		if s.user != 0 {
			user = s.user
		}
		if _, err := db.Exec(`INSERT INTO status_change_histories (historyable_type, historyable_id, status, user_id, created_at, updated_at) VALUES ('orders', $1, $2, $3::bigint, $4, $4)`,
			id, s.status, user, s.at); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Exec(`DELETE FROM transactions WHERE payer_type = 'orders' AND payer_id = $1`, id)
		db.Exec(`DELETE FROM status_change_histories WHERE historyable_type = 'orders' AND historyable_id = $1`, id)
		db.Exec(`DELETE FROM order_items WHERE order_id = $1`, id)
		db.Exec(`DELETE FROM orders WHERE id = $1`, id)
	})
	return id
}

func seedPayment(t *testing.T, db *sqlx.DB, orderID int, amount float64, date string, deleted bool) {
	t.Helper()
	var deletedAt interface{}
	if deleted {
		deletedAt = time.Now()
	}
	if _, err := db.Exec(`INSERT INTO transactions (company_id, payer_type, payer_id, amount, transaction_date, deleted_at) VALUES ($1, 'orders', $2, $3, $4, $5)`,
		demo2Company, orderID, amount, date, deletedAt); err != nil {
		t.Fatal(err)
	}
}

func day(s string) time.Time {
	d, _ := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	return d
}

func TestPeriodReportWashedFirstTransitionOnly(t *testing.T) {
	db := testDB(t)
	repo := NewStatisticsRepo(db)
	// A: 3 → 4 → yana 3; faqat birinchi o'tish sanaladi.
	seedReportOrder(t, db, day("2001-03-01 09:00"), "", []reportStep{
		{2, day("2001-03-01 10:00"), 90001}, {3, day("2001-03-05 10:00"), 90001},
		{4, day("2001-03-06 10:00"), 90002}, {3, day("2001-03-07 10:00"), 90002},
	}, [][4]interface{}{{"area", 1000, 3, 4}, {"area", 1000, 2, 2}, {"piece", 50000, 1, 1}})
	// B: oxirgi kun 23:59 — kiradi.
	seedReportOrder(t, db, day("2001-03-20 09:00"), "", []reportStep{{5, day("2001-03-31 23:59"), 90003}},
		[][4]interface{}{{"area", 1000, 1, 5}})
	// C: keyingi kun 00:00 — kirmaydi.
	seedReportOrder(t, db, day("2001-03-20 09:00"), "", []reportStep{{3, day("2001-04-01 00:00"), 90003}},
		[][4]interface{}{{"area", 1000, 10, 10}})

	r, err := repo.GetPeriodReport(demo2Company, "2001-03-01", "2001-03-31", "2001-02-01", "2001-02-28", 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.Washed.Orders != 2 || r.Washed.Items != 4 || math.Abs(r.Washed.M2-21) > 0.001 {
		t.Fatalf("washed = %+v, want 2 orders, 4 items, 21 m2", r.Washed)
	}
	if len(r.Washed.ByUser) != 2 || r.Washed.ByUser[0].M2 != 16 || *r.Washed.ByUser[0].UserID != 90001 {
		t.Fatalf("by_user = %+v, want 90001 first with 16 m2", r.Washed.ByUser)
	}
	if len(r.Washed.ByType) == 0 || r.Washed.ByType[0].Unit != "area" {
		t.Fatalf("by_type = %+v, want area first", r.Washed.ByType)
	}
	// O'rtacha chek: A = 12000+4000+50000 = 66000, B = 5000 → 35500.
	if r.Money.AvgCheck != 35500 {
		t.Fatalf("avg_check = %v, want 35500", r.Money.AvgCheck)
	}
}

func TestPeriodReportMoneyAndUnpaid(t *testing.T) {
	db := testDB(t)
	repo := NewStatisticsRepo(db)
	delivered := func(paid float64) int {
		id := seedReportOrder(t, db, day("2001-05-01 09:00"), "", []reportStep{{6, day("2001-05-10 12:00"), 0}},
			[][4]interface{}{{"area", 10000, 2, 5}}) // summa 100 000
		seedPayment(t, db, id, paid, "2001-05-10", false)
		return id
	}
	delivered(95000) // farq 5 000 < 10 000 — to'langan
	delivered(50000) // farq 50 000 — to'lanmagan
	other := seedReportOrder(t, db, day("2001-05-01 09:00"), "", nil, nil)
	seedPayment(t, db, other, 100000, "2001-05-15", false)
	seedPayment(t, db, other, 50000, "2001-05-15", true) // o'chirilgan

	var purpose int
	if err := db.QueryRow(`INSERT INTO payment_purposes (company_id, name, type) VALUES ($1, 'Test xarajat', 2) RETURNING id`, demo2Company).Scan(&purpose); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DELETE FROM transactions WHERE payment_purpose_id = $1`, purpose)
		db.Exec(`DELETE FROM payment_purposes WHERE id = $1`, purpose)
	})
	if _, err := db.Exec(`INSERT INTO transactions (company_id, payer_type, payer_id, amount, transaction_date, payment_purpose_id) VALUES ($1, 'users', 90001, 30000, '2001-05-20', $2)`, demo2Company, purpose); err != nil {
		t.Fatal(err)
	}

	r, err := repo.GetPeriodReport(demo2Company, "2001-05-01", "2001-05-31", "2001-04-01", "2001-04-30", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if r.Money.Income != 245000 || r.Money.Expense != 30000 {
		t.Fatalf("money = %+v, want income 245000, expense 30000", r.Money)
	}
	if r.Money.UnpaidOrders != 1 || r.Money.UnpaidAmount != 50000 {
		t.Fatalf("unpaid = %d / %v, want 1 / 50000", r.Money.UnpaidOrders, r.Money.UnpaidAmount)
	}
	if len(r.Expenses) != 1 || r.Expenses[0].Name != "Test xarajat" || r.Expenses[0].Amount != 30000 {
		t.Fatalf("expenses = %+v", r.Expenses)
	}
	if r.Speed.TotalSec == nil {
		t.Fatal("speed.total_sec is nil for delivered orders")
	}
}

func TestPeriodReportEmptyPeriod(t *testing.T) {
	db := testDB(t)
	repo := NewStatisticsRepo(db)
	r, err := repo.GetPeriodReport(demo2Company, "2001-01-01", "2001-01-31", "2000-12-01", "2000-12-31", 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.Washed.Orders != 0 || r.Money.Income != 0 || r.Clients.Orders != 0 {
		t.Fatalf("not empty: %+v %+v %+v", r.Washed, r.Money, r.Clients)
	}
	if r.Washed.ByType == nil || r.Washed.ByUser == nil || r.Expenses == nil || r.Now == nil || r.Months == nil {
		t.Fatal("lists must be empty slices, not nil")
	}
	if r.Speed.TotalSec != nil {
		t.Fatalf("speed.total_sec = %v, want nil", *r.Speed.TotalSec)
	}
}

func TestPeriodReportClientsReturning(t *testing.T) {
	db := testDB(t)
	repo := NewStatisticsRepo(db)
	seedReportOrder(t, db, day("2001-07-05 10:00"), "+998 90 111-22-33", nil, nil)
	seedReportOrder(t, db, day("2001-07-15 10:00"), "901112233", nil, nil) // o'sha raqam, 10 kundan keyin
	seedReportOrder(t, db, day("2001-07-16 10:00"), "+998 90 999-88-77", nil, nil)

	r, err := repo.GetPeriodReport(demo2Company, "2001-07-10", "2001-07-31", "2001-06-18", "2001-07-09", 0)
	if err != nil {
		t.Fatal(err)
	}
	if r.Clients.Orders != 2 || r.Clients.Returning != 1 {
		t.Fatalf("clients = %+v, want 2 / 1", r.Clients)
	}
}

func TestPeriodReportNowCountsCurrentStatus(t *testing.T) {
	db := testDB(t)
	repo := NewStatisticsRepo(db)
	count := func() (int, int) {
		r, err := repo.GetPeriodReport(demo2Company, "2001-01-01", "2001-01-31", "2000-12-01", "2000-12-31", 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range r.Now {
			if s.Number == 2 {
				return s.Count, s.OldestDays
			}
		}
		return 0, 0
	}
	before, _ := count()
	seedReportOrder(t, db, time.Now().AddDate(0, 0, -30), "", []reportStep{{2, time.Now().AddDate(0, 0, -20), 0}}, nil)
	after, oldest := count()
	if after != before+1 || oldest < 20 {
		t.Fatalf("status 2: before %d, after %d, oldest %d; want +1 and >= 20 days", before, after, oldest)
	}
}
