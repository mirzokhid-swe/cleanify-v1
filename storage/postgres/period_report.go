package postgres

import (
	"database/sql"

	"bw-erp/helper"
	"bw-erp/models"
)

// Davr hisoboti: cleanify-docs/implementation/davr-hisoboti.md ("Ta'riflar").
// Har bo'lim alohida oddiy so'rov. Sanalar yyyy-MM-dd, ikkala chegara kiradi.

// Yuvilgan payt: buyurtma birinchi marta >=3 holatga o'tgan qator (:from..:to ichida).
// items: shu buyurtmalarning buyumlari, qty birlik bo'yicha, amount = narx × qty.
const periodWashedCTE = `WITH washed AS (
  SELECT h.historyable_id AS order_id, h.user_id
  FROM status_change_histories h
  JOIN orders o ON o.id = h.historyable_id
  WHERE h.historyable_type = 'orders' AND h.status >= 3 AND o.company_id = :company_id
    AND h.created_at >= :from::date AND h.created_at < :to::date + 1
    AND NOT EXISTS (
      SELECT 1 FROM status_change_histories e
      WHERE e.historyable_type = 'orders' AND e.historyable_id = h.historyable_id AND e.status >= 3
        AND (e.created_at < h.created_at OR (e.created_at = h.created_at AND e.id < h.id)))
), items AS (
  SELECT w.order_id, i.order_item_type_id, i.type, i.unit,
         CASE WHEN i.unit = 'area' THEN i.width * i.height WHEN i.unit IN ('length', 'weight') THEN i.width ELSE 1 END AS qty,
         i.price * CASE WHEN i.unit = 'area' THEN i.width * i.height WHEN i.unit IN ('length', 'weight') THEN i.width ELSE 1 END AS amount
  FROM washed w
  JOIN order_items i ON i.order_id = w.order_id AND COALESCE(i.status, 1) > 0
)
`

// Topshirilgan payt: birinchi marta 6 holatiga o'tgan qator (:from..:to ichida).
const periodDeliveredCTE = `WITH delivered AS (
  SELECT h.historyable_id AS order_id, h.created_at AS at
  FROM status_change_histories h
  JOIN orders o ON o.id = h.historyable_id
  WHERE h.historyable_type = 'orders' AND h.status = 6 AND o.company_id = :company_id
    AND h.created_at >= :from::date AND h.created_at < :to::date + 1
    AND NOT EXISTS (
      SELECT 1 FROM status_change_histories e
      WHERE e.historyable_type = 'orders' AND e.historyable_id = h.historyable_id AND e.status = 6
        AND (e.created_at < h.created_at OR (e.created_at = h.created_at AND e.id < h.id)))
)
`

func (stg *statisticsRepo) periodQuery(query string, params map[string]interface{}) (*sql.Rows, error) {
	q, args := helper.ReplaceQueryParams(query, params)
	return stg.db.Query(q, args...)
}

func (stg *statisticsRepo) periodRow(query string, params map[string]interface{}, dest ...interface{}) error {
	q, args := helper.ReplaceQueryParams(query, params)
	return stg.db.QueryRow(q, args...).Scan(dest...)
}

func (stg *statisticsRepo) GetPeriodReport(companyID, from, to, prevFrom, prevTo string, tolerance int) (models.PeriodReport, error) {
	r := models.NewPeriodReport()
	cur := map[string]interface{}{"company_id": companyID, "from": from, "to": to}
	prev := map[string]interface{}{"company_id": companyID, "from": prevFrom, "to": prevTo}

	// Yuvildi: jami, o'rtacha chek
	err := stg.periodRow(periodWashedCTE+`SELECT
  (SELECT count(*) FROM washed),
  (SELECT count(*) FROM items),
  COALESCE((SELECT sum(qty) FROM items WHERE unit = 'area'), 0),
  COALESCE((SELECT round(avg(s)::numeric) FROM (SELECT sum(amount) AS s FROM items GROUP BY order_id) x), 0)`,
		cur, &r.Washed.Orders, &r.Washed.Items, &r.Washed.M2, &r.Money.AvgCheck)
	if err != nil {
		return r, err
	}
	if err := stg.periodRow(periodWashedCTE+`SELECT COALESCE((SELECT sum(qty) FROM items WHERE unit = 'area'), 0)`,
		prev, &r.Washed.PrevM2); err != nil {
		return r, err
	}

	// Yuvildi: turlar bo'yicha (avval m², keyin miqdor bo'yicha)
	rows, err := stg.periodQuery(periodWashedCTE+`SELECT COALESCE(MAX(t.name), MAX(it.type), ''), it.unit, count(*), sum(it.qty)
FROM items it
LEFT JOIN order_item_types t ON t.id = it.order_item_type_id
GROUP BY it.order_item_type_id, it.unit
ORDER BY (it.unit = 'area') DESC, 4 DESC`, cur)
	if err != nil {
		return r, err
	}
	for rows.Next() {
		var row models.PeriodTypeRow
		if err := rows.Scan(&row.Name, &row.Unit, &row.Count, &row.Qty); err != nil {
			rows.Close()
			return r, err
		}
		r.Washed.ByType = append(r.Washed.ByType, row)
	}
	rows.Close()

	// Yuvildi: xodimlar bo'yicha (>=3 ga birinchi o'tkazgan)
	rows, err = stg.periodQuery(periodWashedCTE+`SELECT w.user_id, COALESCE(u.fullname, ''), count(DISTINCT w.order_id),
       COALESCE(sum(it.qty) FILTER (WHERE it.unit = 'area'), 0)
FROM washed w
LEFT JOIN items it ON it.order_id = w.order_id
LEFT JOIN users u ON u.id = w.user_id
GROUP BY w.user_id, u.fullname
ORDER BY 4 DESC, 3 DESC`, cur)
	if err != nil {
		return r, err
	}
	for rows.Next() {
		var row models.PeriodUserRow
		var userID sql.NullInt64
		if err := rows.Scan(&userID, &row.Name, &row.Orders, &row.M2); err != nil {
			rows.Close()
			return r, err
		}
		if userID.Valid {
			row.UserID = &userID.Int64
		}
		r.Washed.ByUser = append(r.Washed.ByUser, row)
	}
	rows.Close()

	// Pul: tushgan pul va xarajat, joriy va oldingi davr
	const incomeQuery = `SELECT COALESCE(sum(amount), 0) FROM transactions
WHERE company_id = :company_id AND payer_type = 'orders' AND deleted_at IS NULL
  AND transaction_date >= :from::date AND transaction_date <= :to::date`
	const expenseQuery = `SELECT COALESCE(sum(t.amount), 0) FROM transactions t
JOIN payment_purposes p ON p.id = t.payment_purpose_id
WHERE t.company_id = :company_id AND p.type = 2 AND t.deleted_at IS NULL
  AND t.transaction_date >= :from::date AND t.transaction_date <= :to::date`
	if err := stg.periodRow(incomeQuery, cur, &r.Money.Income); err != nil {
		return r, err
	}
	if err := stg.periodRow(incomeQuery, prev, &r.Money.PrevIncome); err != nil {
		return r, err
	}
	if err := stg.periodRow(expenseQuery, cur, &r.Money.Expense); err != nil {
		return r, err
	}
	if err := stg.periodRow(expenseQuery, prev, &r.Money.PrevExpense); err != nil {
		return r, err
	}

	// Pul: davrda topshirilgan, lekin farqi "Ruxsat etilgan farq"dan katta
	unpaid := map[string]interface{}{"company_id": companyID, "from": from, "to": to, "tolerance": tolerance}
	if err := stg.periodRow(periodDeliveredCTE+`, debt AS (
  SELECT d.order_id,
         COALESCE((SELECT sum(i.price * CASE WHEN i.unit = 'area' THEN i.width * i.height WHEN i.unit IN ('length', 'weight') THEN i.width ELSE 1 END)
                   FROM order_items i WHERE i.order_id = d.order_id AND COALESCE(i.status, 1) > 0), 0)
       - COALESCE((SELECT sum(t.amount) FROM transactions t
                   WHERE t.payer_type = 'orders' AND t.payer_id = d.order_id AND t.deleted_at IS NULL), 0) AS rest
  FROM delivered d
)
SELECT count(*), COALESCE(sum(rest), 0) FROM debt WHERE rest > :tolerance`,
		unpaid, &r.Money.UnpaidOrders, &r.Money.UnpaidAmount); err != nil {
		return r, err
	}

	// Xarajatlar toifa bo'yicha
	rows, err = stg.periodQuery(`SELECT p.name, sum(t.amount) FROM transactions t
JOIN payment_purposes p ON p.id = t.payment_purpose_id
WHERE t.company_id = :company_id AND p.type = 2 AND t.deleted_at IS NULL
  AND t.transaction_date >= :from::date AND t.transaction_date <= :to::date
GROUP BY p.name
ORDER BY 2 DESC`, cur)
	if err != nil {
		return r, err
	}
	for rows.Next() {
		var row models.PeriodExpenseRow
		if err := rows.Scan(&row.Name, &row.Amount); err != nil {
			rows.Close()
			return r, err
		}
		r.Expenses = append(r.Expenses, row)
	}
	rows.Close()

	// Qancha vaqtda qaytadi: davrda topshirilganlar, mediana (sekund)
	var pickup, wash, deliver, total sql.NullFloat64
	if err := stg.periodRow(periodDeliveredCTE+`, x AS (
  SELECT o.created_at AS t1, d.at AS t6,
         (SELECT min(h.created_at) FROM status_change_histories h
          WHERE h.historyable_type = 'orders' AND h.historyable_id = d.order_id AND h.status = 2) AS t2,
         (SELECT min(h.created_at) FROM status_change_histories h
          WHERE h.historyable_type = 'orders' AND h.historyable_id = d.order_id AND h.status >= 3) AS t3
  FROM delivered d JOIN orders o ON o.id = d.order_id
)
SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM t2 - t1)),
       percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM t3 - t2)),
       percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM t6 - t3)),
       percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM t6 - t1))
FROM x`, cur, &pickup, &wash, &deliver, &total); err != nil {
		return r, err
	}
	for _, f := range []struct {
		v   sql.NullFloat64
		dst **float64
	}{{pickup, &r.Speed.PickupSec}, {wash, &r.Speed.WashSec}, {deliver, &r.Speed.DeliverSec}, {total, &r.Speed.TotalSec}} {
		if f.v.Valid {
			v := f.v.Float64
			*f.dst = &v
		}
	}

	// Hozir ishda: davrga bog'liq emas
	rows, err = stg.periodQuery(`SELECT s.number, COALESCE(s.name, ''), COALESCE(s.color, ''), count(*),
       max(floor(extract(epoch FROM now() - COALESCE(
         (SELECT max(h.created_at) FROM status_change_histories h
          WHERE h.historyable_type = 'orders' AND h.historyable_id = o.id AND h.status = o.status),
         o.created_at)) / 86400))::int
FROM orders o
JOIN order_statuses s ON s.company_id = o.company_id AND s.number = o.status
WHERE o.company_id = :company_id AND o.status <> 6
GROUP BY s.number, s.name, s.color, s."order"
ORDER BY s."order", s.number`, map[string]interface{}{"company_id": companyID})
	if err != nil {
		return r, err
	}
	for rows.Next() {
		var row models.PeriodNowRow
		if err := rows.Scan(&row.Number, &row.Name, &row.Color, &row.Count, &row.OldestDays); err != nil {
			rows.Close()
			return r, err
		}
		r.Now = append(r.Now, row)
	}
	rows.Close()

	// Mijozlar: davrda yaratilgan buyurtmalar, telefonning oxirgi 9 raqami bo'yicha
	if err := stg.periodRow(`WITH o AS (
  SELECT right(regexp_replace(COALESCE(phone, ''), '\D', '', 'g'), 9) AS ph, created_at
  FROM orders WHERE company_id = :company_id
)
SELECT count(*),
       count(*) FILTER (WHERE ph <> '' AND EXISTS (
         SELECT 1 FROM o o2 WHERE o2.ph = o.ph AND o2.created_at < o.created_at - interval '1 day'))
FROM o
WHERE created_at >= :from::date AND created_at < :to::date + 1`, cur, &r.Clients.Orders, &r.Clients.Returning); err != nil {
		return r, err
	}

	// Oylar bo'yicha: :to oyi bilan tugaydigan 12 oy, korxonaning birinchi oyidan
	rows, err = stg.periodQuery(`WITH months AS (
  SELECT generate_series(date_trunc('month', :to::date) - interval '11 months', date_trunc('month', :to::date), interval '1 month')::date AS m
), w AS (
  SELECT date_trunc('month', h.created_at)::date AS m, h.historyable_id AS order_id
  FROM status_change_histories h
  JOIN orders o ON o.id = h.historyable_id
  WHERE h.historyable_type = 'orders' AND h.status >= 3 AND o.company_id = :company_id
    AND h.created_at >= (SELECT min(m) FROM months) AND h.created_at < :to::date + 1
    AND NOT EXISTS (
      SELECT 1 FROM status_change_histories e
      WHERE e.historyable_type = 'orders' AND e.historyable_id = h.historyable_id AND e.status >= 3
        AND (e.created_at < h.created_at OR (e.created_at = h.created_at AND e.id < h.id)))
), a AS (
  SELECT w.m, sum(i.width * i.height) AS m2
  FROM w JOIN order_items i ON i.order_id = w.order_id AND COALESCE(i.status, 1) > 0 AND i.unit = 'area'
  GROUP BY w.m
), p AS (
  SELECT date_trunc('month', transaction_date)::date AS m, sum(amount) AS s
  FROM transactions
  WHERE company_id = :company_id AND payer_type = 'orders' AND deleted_at IS NULL
    AND transaction_date >= (SELECT min(m) FROM months) AND transaction_date <= :to::date
  GROUP BY 1
)
SELECT to_char(months.m, 'YYYY-MM'), COALESCE(p.s, 0), COALESCE(a.m2, 0)
FROM months
LEFT JOIN a ON a.m = months.m
LEFT JOIN p ON p.m = months.m
WHERE months.m >= date_trunc('month', (SELECT min(created_at) FROM orders WHERE company_id = :company_id))::date
ORDER BY months.m`, map[string]interface{}{"company_id": companyID, "to": to})
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var row models.PeriodMonthRow
		if err := rows.Scan(&row.Month, &row.Income, &row.M2); err != nil {
			return r, err
		}
		r.Months = append(r.Months, row)
	}
	return r, rows.Err()
}
