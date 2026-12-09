package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestCalculatePrayerTimes_VariesByDateAndLocation(t *testing.T) {
	dec := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	jun := time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)

	jakartaDec := calculatePrayerTimes(dec, -6.2088, 106.8456)
	jakartaJun := calculatePrayerTimes(jun, -6.2088, 106.8456)

	if jakartaDec["subuh"] == jakartaJun["subuh"] && jakartaDec["maghrib"] == jakartaJun["maghrib"] {
		t.Fatalf("expected prayer times to vary by date, got identical dec=%v jun=%v", jakartaDec, jakartaJun)
	}

	surabayaDec := calculatePrayerTimes(dec, -7.2575, 112.7521)
	if jakartaDec["dzuhur"] == surabayaDec["dzuhur"] {
		t.Fatalf("expected dzuhur to differ between Jakarta (%v) and Surabaya (%v)", jakartaDec["dzuhur"], surabayaDec["dzuhur"])
	}

	// Verify chronological order for Jakarta on Dec 9
	keys := []string{"imsak", "subuh", "terbit", "dhuha", "dzuhur", "ashar", "maghrib", "isya"}
	prev := ""
	for _, k := range keys {
		val, ok := jakartaDec[k].(string)
		if !ok || len(val) != 5 || val[2] != ':' {
			t.Fatalf("invalid time format for %s: %v", k, jakartaDec[k])
		}
		if prev != "" && val <= prev {
			t.Fatalf("expected %s (%s) > previous (%s)", k, val, prev)
		}
		prev = val
	}
}

func TestTimezoneOffsetHours(t *testing.T) {
	if got := timezoneOffsetHours(-7.2575, 112.7521); got != 7 {
		t.Fatalf("Surabaya expected WIB (+7), got %v", got)
	}
	if got := timezoneOffsetHours(-5.1477, 119.4327); got != 8 {
		t.Fatalf("Makassar expected WITA (+8), got %v", got)
	}
	if got := timezoneOffsetHours(-2.5916, 140.6690); got != 9 {
		t.Fatalf("Jayapura expected WIT (+9), got %v", got)
	}
}

func TestGetPrayerTimes_HTTP(t *testing.T) {
	app := fiber.New()
	h := NewPrayerHandler(nil, nil)
	app.Get("/api/v1/prayer-times", h.GetPrayerTimes)

	req := httptest.NewRequest("GET", "/api/v1/prayer-times?lat=-7.5666&lng=110.8166&date=2026-12-09", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var body struct {
		Data struct {
			Date        string            `json:"date"`
			PrayerTimes map[string]string `json:"prayer_times"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Data.Date != "2026-12-09" {
		t.Fatalf("unexpected response body: %+v", body)
	}
	for _, k := range []string{"imsak", "subuh", "terbit", "dhuha", "dzuhur", "ashar", "maghrib", "isya"} {
		if body.Data.PrayerTimes[k] == "" {
			t.Fatalf("missing prayer time key %q", k)
		}
	}
}
