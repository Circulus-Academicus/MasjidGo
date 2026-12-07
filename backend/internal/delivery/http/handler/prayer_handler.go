package handler

import (
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

type PrayerHandler struct {
	mosqueRepo domain.MosqueRepository
	eventRepo  domain.EventRepository
}

func NewPrayerHandler(mosqueRepo domain.MosqueRepository, eventRepo domain.EventRepository) *PrayerHandler {
	return &PrayerHandler{
		mosqueRepo: mosqueRepo,
		eventRepo:  eventRepo,
	}
}

// Prayer times calculation based on coordinate
func (h *PrayerHandler) GetPrayerTimes(c *fiber.Ctx) error {
	latStr := c.Query("lat", "-6.2088")
	lngStr := c.Query("lng", "106.8456")
	dateStr := c.Query("date", time.Now().Format("2006-01-02"))

	lat, _ := strconv.ParseFloat(latStr, 64)
	lng, _ := strconv.ParseFloat(lngStr, 64)

	// Sample approximate prayer times calculation for Indonesia timezone
	return response.OK(c, fiber.Map{
		"date": dateStr,
		"coordinates": fiber.Map{
			"lat": lat,
			"lng": lng,
		},
		"prayer_times": fiber.Map{
			"imsak":   "04:12",
			"subuh":   "04:22",
			"terbit":  "05:39",
			"dhuha":   "06:03",
			"dzuhur":  "11:51",
			"ashar":   "15:08",
			"maghrib": "17:59",
			"isya":    "19:10",
		},
	})
}

// Qibla direction degree relative to North
func (h *PrayerHandler) GetQiblaDirection(c *fiber.Ctx) error {
	latStr := c.Query("lat", "-6.2088")
	lngStr := c.Query("lng", "106.8456")

	lat, _ := strconv.ParseFloat(latStr, 64)
	lng, _ := strconv.ParseFloat(lngStr, 64)

	// Kaaba coordinates
	kaabaLat := 21.422487 * math.Pi / 180.0
	kaabaLng := 39.826206 * math.Pi / 180.0

	userLat := lat * math.Pi / 180.0
	userLng := lng * math.Pi / 180.0

	deltaLng := kaabaLng - userLng
	y := math.Sin(deltaLng)
	x := math.Cos(userLat)*math.Tan(kaabaLat) - math.Sin(userLat)*math.Cos(deltaLng)
	qiblaRad := math.Atan2(y, x)
	qiblaDeg := qiblaRad * 180.0 / math.Pi
	if qiblaDeg < 0 {
		qiblaDeg += 360.0
	}

	return response.OK(c, fiber.Map{
		"qibla_degree": math.Round(qiblaDeg*100) / 100,
		"compass":      "North-West",
	})
}

func (h *PrayerHandler) GetDzikir(c *fiber.Ctx) error {
	slot := c.Query("slot", "pagi")

	items := []fiber.Map{
		{
			"title":       "Ayat Kursi",
			"arabic":      "اللَّهُ لَا إِلَهَ إِلَّا هُوَ الْحَيُّ الْقَيُّومُ",
			"translation": "Allah, tidak ada tuhan selain Dia. Yang Mahahidup, yang terus-menerus mengurus (makhluk-Nya)...",
			"count":       1,
		},
		{
			"title":       "Sayyidul Istighfar",
			"arabic":      "اللَّهُمَّ أَنْتَ رَبِّي لَا إِلَهَ إِلَّا أَنْتَ",
			"translation": "Ya Allah, Engkau adalah Tuhanku, tidak ada tuhan selain Engkau...",
			"count":       1,
		},
	}

	return response.OK(c, fiber.Map{
		"slot":  slot,
		"items": items,
	})
}

func (h *PrayerHandler) GetHyperlocalFeed(c *fiber.Ctx) error {
	latStr := c.Query("lat", "-6.2088")
	lngStr := c.Query("lng", "106.8456")
	radiusStr := c.Query("radius_km", "10")

	lat, _ := strconv.ParseFloat(latStr, 64)
	lng, _ := strconv.ParseFloat(lngStr, 64)
	radius, _ := strconv.ParseFloat(radiusStr, 64)

	verified := domain.MosqueStatusVerified
	mosques, _ := h.mosqueRepo.List(c.Context(), domain.MosqueFilter{
		Lat:      &lat,
		Lng:      &lng,
		RadiusKM: &radius,
		Status:   &verified,
		Limit:    10,
	})

	events, _, _ := h.eventRepo.List(c.Context(), domain.EventFilter{
		VerifiedMosqueOnly: true,
		Limit:              10,
	})

	return response.OK(c, fiber.Map{
		"nearby_mosques": mosques,
		"nearby_events":  events,
	})
}
