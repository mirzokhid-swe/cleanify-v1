package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// SettingDef describes one company setting: its JSON type, default value and
// (for enums) the allowed values. The catalog is the single source of truth;
// the front keeps a copy of the defaults in constants/company-settings.js.
type SettingDef struct {
	Type    string // "bool", "int", "number", "enum"
	Default interface{}
	Values  []string
	Min     *int
	Max     *int
}

var ErrUnknownSetting = errors.New("unknown setting")

var zero = 0
var one = 1
var seven = 7
var hundred = 100
var oneEighty = 180

var SettingsCatalog = map[string]SettingDef{
	"order_card_code":         {Type: "bool", Default: false},
	"lock_delivered_status":   {Type: "bool", Default: false},
	"deliver_without_payment": {Type: "bool", Default: false},
	"payment_tolerance":       {Type: "int", Default: 0, Min: &zero},
	"volume_mode":             {Type: "enum", Default: "type", Values: []string{"type", "worker"}},
	"volume_skip_countable":   {Type: "bool", Default: false},
	"kpi_enabled":             {Type: "bool", Default: false},
	"storage_slots":           {Type: "bool", Default: false},
	// Buyum qo'shishda "Soni" maydoni va uning eng katta qiymati.
	"item_count_enabled": {Type: "bool", Default: true},
	"item_count_max":     {Type: "int", Default: 20, Min: &one, Max: &hundred},
	// Kuryer (user_companies.is_courier) buyum qo'shganda "Yuvilgan" belgisi
	// standart holatda yoqiqmi. false bo'lsa kuryer uchun belgilanmagan ochiladi.
	"courier_item_washed": {Type: "bool", Default: true},
// Buyurtma "Olingan" (2) ga o'tganda auth bot xodimdan lokatsiya so'raydi.
	"telegram_location": {Type: "bool", Default: false},
	// Ro'yxat kartasi va buyurtma sahifasida raqamli ID ko'rsatiladimi.
	"order_id_visible": {Type: "bool", Default: false},
	// To'lov chegarasi: to'lov buyurtma summasidan ko'pi bilan percent% ga
	// farq qilsin (summa − percent% … summa + percent%).
	// scope: har bir to'lov yoki jami to'langan.
	"payment_limit_enabled": {Type: "bool", Default: false},
	"payment_limit_percent": {Type: "int", Default: 15, Min: &one, Max: &hundred},
	"payment_limit_scope":   {Type: "enum", Default: "total", Values: []string{"total", "transaction"}},
	// "Obyom" ulushi, % (oldin Laravel KpiController::shares 7.5/3.5).
	"kpi_share_accepted":  {Type: "number", Default: 7.5, Min: &zero, Max: &hundred},
	"kpi_share_delivered": {Type: "number", Default: 3.5, Min: &zero, Max: &hundred},
	// "Holatlar bo'yicha ko'rsatkichlar" bandi menyuda va uning davri (kun).
	"status_metrics_enabled": {Type: "bool", Default: false},
	"status_metrics_days":    {Type: "int", Default: 40, Min: &seven, Max: &oneEighty},
}

// DefaultSettings returns every catalog key with its default as JSON.
func DefaultSettings() map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(SettingsCatalog))
	for key, def := range SettingsCatalog {
		b, _ := json.Marshal(def.Default)
		out[key] = b
	}
	return out
}

// ValidateSetting checks that raw is a valid JSON value for key and returns it
// normalised (whitespace trimmed, numbers re-encoded).
func ValidateSetting(key string, raw json.RawMessage) (json.RawMessage, error) {
	def, ok := SettingsCatalog[key]
	if !ok {
		return nil, ErrUnknownSetting
	}
	raw = bytes.TrimSpace(raw)
	switch def.Type {
	case "bool":
		var v bool
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s must be true or false", key)
		}
		return json.Marshal(v)
	case "int":
		var any interface{}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&any); err != nil {
			return nil, fmt.Errorf("%s must be an integer", key)
		}
		n, ok := any.(json.Number)
		if !ok {
			return nil, fmt.Errorf("%s must be an integer", key)
		}
		v, err := n.Int64()
		if err != nil {
			return nil, fmt.Errorf("%s must be an integer", key)
		}
		if def.Min != nil && v < int64(*def.Min) {
			return nil, fmt.Errorf("%s must be >= %d", key, *def.Min)
		}
		if def.Max != nil && v > int64(*def.Max) {
			return nil, fmt.Errorf("%s must be <= %d", key, *def.Max)
		}
		return json.Marshal(v)
	case "number":
		var any interface{}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&any); err != nil {
			return nil, fmt.Errorf("%s must be a number", key)
		}
		n, ok := any.(json.Number)
		if !ok {
			return nil, fmt.Errorf("%s must be a number", key)
		}
		v, err := n.Float64()
		if err != nil {
			return nil, fmt.Errorf("%s must be a number", key)
		}
		if def.Min != nil && v < float64(*def.Min) {
			return nil, fmt.Errorf("%s must be >= %d", key, *def.Min)
		}
		if def.Max != nil && v > float64(*def.Max) {
			return nil, fmt.Errorf("%s must be <= %d", key, *def.Max)
		}
		return json.Marshal(v)
	case "enum":
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("%s must be one of %v", key, def.Values)
		}
		for _, allowed := range def.Values {
			if v == allowed {
				return json.Marshal(v)
			}
		}
		return nil, fmt.Errorf("%s must be one of %v", key, def.Values)
	}
	return nil, ErrUnknownSetting
}

// MergeSettings lays the stored rows over the defaults so every key is present.
func MergeSettings(rows map[string]json.RawMessage) map[string]json.RawMessage {
	out := DefaultSettings()
	for key, value := range rows {
		if _, ok := SettingsCatalog[key]; ok {
			out[key] = value
		}
	}
	return out
}

// StatusMetricsDays: holat ko'rsatkichlari davri (kun). Bo'sh yoki buzuq
// qiymatda standart 40. settings — MergeSettings yoki GetShow().Settings.
func StatusMetricsDays(settings map[string]json.RawMessage) int {
	days := 0
	_ = json.Unmarshal(settings["status_metrics_days"], &days)
	if days < 1 {
		return 40
	}
	return days
}

// PaymentTolerance: "Ruxsat etilgan farq" (so'm). Bo'sh yoki buzuq qiymatda 0.
func PaymentTolerance(settings map[string]json.RawMessage) int {
	tolerance := 0
	_ = json.Unmarshal(settings["payment_tolerance"], &tolerance)
	return tolerance
}

type UpdateCompanySettingRequest struct {
	Key   string          `json:"key" binding:"required"`
	Value json.RawMessage `json:"value" binding:"required"`
}

// ItemCountMax: bitta so'rovda nechta bir xil buyum qo'shsa bo'ladi.
// "Soni" o'chirilgan bo'lsa 1. settings — MergeSettings natijasi.
func ItemCountMax(settings map[string]json.RawMessage) int {
	var enabled bool
	_ = json.Unmarshal(settings["item_count_enabled"], &enabled)
	if !enabled {
		return 1
	}
	max := 1
	_ = json.Unmarshal(settings["item_count_max"], &max)
	if max < 1 {
		return 1
	}
	return max
}
