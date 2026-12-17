package models

import (
	"encoding/json"
	"testing"
)

func TestValidatePeriodReport(t *testing.T) {
	ok := PeriodReportRequest{CompanyID: "c", From: "2026-11-01", To: "2026-11-30", PrevFrom: "2026-10-01", PrevTo: "2026-10-31"}
	if err := ValidatePeriodReport(ok); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	year := ok
	year.From, year.To = "2025-01-01", "2025-12-31"
	if err := ValidatePeriodReport(year); err != nil {
		t.Fatalf("365 days rejected: %v", err)
	}

	bad := map[string]func(r *PeriodReportRequest){
		"no such day":     func(r *PeriodReportRequest) { r.From = "2026-11-31" },
		"dotted format":   func(r *PeriodReportRequest) { r.From = "01.11.2026" },
		"empty prev_to":   func(r *PeriodReportRequest) { r.PrevTo = "" },
		"from after to":   func(r *PeriodReportRequest) { r.From, r.To = "2026-11-30", "2026-11-01" },
		"prev reversed":   func(r *PeriodReportRequest) { r.PrevFrom, r.PrevTo = "2026-10-31", "2026-10-01" },
		"longer than 366": func(r *PeriodReportRequest) { r.From, r.To = "2025-01-01", "2026-01-02" },
	}
	for name, change := range bad {
		r := ok
		change(&r)
		if err := ValidatePeriodReport(r); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestPaymentTolerance(t *testing.T) {
	if got := PaymentTolerance(nil); got != 0 {
		t.Fatalf("nil settings: %d", got)
	}
	if got := PaymentTolerance(map[string]json.RawMessage{"payment_tolerance": json.RawMessage("10000")}); got != 10000 {
		t.Fatalf("10000: %d", got)
	}
	if got := PaymentTolerance(map[string]json.RawMessage{"payment_tolerance": json.RawMessage(`"x"`)}); got != 0 {
		t.Fatalf("broken value: %d", got)
	}
}

func TestPeriodReportEmptyListsEncodeAsArrays(t *testing.T) {
	b, err := json.Marshal(NewPeriodReport())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	_ = json.Unmarshal(b, &m)
	for _, key := range []string{"expenses", "now", "months"} {
		if string(m[key]) != "[]" {
			t.Errorf("%s = %s, want []", key, m[key])
		}
	}
	var w map[string]json.RawMessage
	_ = json.Unmarshal(m["washed"], &w)
	if string(w["by_type"]) != "[]" || string(w["by_user"]) != "[]" {
		t.Errorf("washed lists: %s %s", w["by_type"], w["by_user"])
	}
	var s map[string]json.RawMessage
	_ = json.Unmarshal(m["speed"], &s)
	if string(s["total_sec"]) != "null" {
		t.Errorf("speed.total_sec = %s, want null", s["total_sec"])
	}
}
