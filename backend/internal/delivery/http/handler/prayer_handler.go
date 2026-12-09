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

// Prayer times calculation based on coordinate and date (Kemenag RI standard)
func (h *PrayerHandler) GetPrayerTimes(c *fiber.Ctx) error {
	latStr := c.Query("lat", "-6.2088")
	lngStr := c.Query("lng", "106.8456")
	dateStr := c.Query("date", time.Now().Format("2006-01-02"))

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		lat = -6.2088
	}
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		lng = 106.8456
	}

	targetDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		targetDate = time.Now()
		dateStr = targetDate.Format("2006-01-02")
	}

	times := calculatePrayerTimes(targetDate, lat, lng)

	return response.OK(c, fiber.Map{
		"date": dateStr,
		"coordinates": fiber.Map{
			"lat": lat,
			"lng": lng,
		},
		"prayer_times": times,
	})
}

func calculatePrayerTimes(date time.Time, lat, lng float64) fiber.Map {
	tz := timezoneOffsetHours(lat, lng)
	jd := julianDay(date) - tz/24.0
	decl, eqT := sunPosition(jd + 0.5)

	solarNoon := 12.0 + tz - lng/15.0 - eqT
	latRad := degToRad(lat)

	subuh := solarNoon - hourAngleForAltitude(-20.0, latRad, decl)
	imsak := subuh - 10.0/60.0
	terbit := solarNoon - hourAngleForAltitude(-0.833, latRad, decl)
	dhuha := solarNoon - hourAngleForAltitude(4.5, latRad, decl)
	dzuhur := solarNoon + 2.0/60.0

	asharAlt := radToDeg(math.Atan(1.0 / (1.0 + math.Tan(math.Abs(latRad-decl)))))
	ashar := solarNoon + hourAngleForAltitude(asharAlt, latRad, decl)
	maghrib := solarNoon + hourAngleForAltitude(-0.833, latRad, decl) + 2.0/60.0
	isya := solarNoon + hourAngleForAltitude(-18.0, latRad, decl)

	return fiber.Map{
		"imsak":   formatHours(imsak),
		"subuh":   formatHours(subuh),
		"terbit":  formatHours(terbit),
		"dhuha":   formatHours(dhuha),
		"dzuhur":  formatHours(dzuhur),
		"ashar":   formatHours(ashar),
		"maghrib": formatHours(maghrib),
		"isya":    formatHours(isya),
	}
}

func timezoneOffsetHours(lat, lng float64) float64 {
	// Indonesia bounding box: use official WIB (+7), WITA (+8), WIT (+9) boundaries.
	if lat >= -11.5 && lat <= 6.5 && lng >= 94.5 && lng <= 141.5 {
		if lng < 114.5 {
			return 7
		}
		if lng < 126.5 {
			return 8
		}
		return 9
	}
	return math.Round(lng / 15.0)
}

func julianDay(date time.Time) float64 {
	y := float64(date.Year())
	m := float64(date.Month())
	d := float64(date.Day())

	if m <= 2 {
		y--
		m += 12
	}

	a := math.Floor(y / 100.0)
	b := 2.0 - a + math.Floor(a/4.0)
	return math.Floor(365.25*(y+4716.0)) + math.Floor(30.6001*(m+1.0)) + d + b - 1524.5
}

func sunPosition(jd float64) (declRad, eqTHours float64) {
	d := jd - 2451545.0
	g := normalizeDeg(357.529 + 0.98560028*d)
	q := normalizeDeg(280.459 + 0.98564736*d)
	l := normalizeDeg(q + 1.915*math.Sin(degToRad(g)) + 0.020*math.Sin(degToRad(2.0*g)))
	e := 23.439 - 0.00000036*d

	lRad := degToRad(l)
	eRad := degToRad(e)

	raHours := normalizeDeg(radToDeg(math.Atan2(math.Cos(eRad)*math.Sin(lRad), math.Cos(lRad)))) / 15.0
	eqT := q/15.0 - raHours
	if eqT > 12 {
		eqT -= 24
	} else if eqT < -12 {
		eqT += 24
	}

	decl := math.Asin(math.Sin(eRad) * math.Sin(lRad))
	return decl, eqT
}

func hourAngleForAltitude(altDeg, latRad, declRad float64) float64 {
	cosH := (math.Sin(degToRad(altDeg)) - math.Sin(latRad)*math.Sin(declRad)) / (math.Cos(latRad) * math.Cos(declRad))
	if cosH > 1 {
		cosH = 1
	} else if cosH < -1 {
		cosH = -1
	}
	return radToDeg(math.Acos(cosH)) / 15.0
}

func formatHours(hours float64) string {
	totalMinutes := int(math.Round(hours * 60.0))
	totalMinutes = ((totalMinutes % 1440) + 1440) % 1440
	return strconv.Itoa(totalMinutes/60/10) + strconv.Itoa((totalMinutes/60)%10) + ":" +
		strconv.Itoa((totalMinutes%60)/10) + strconv.Itoa((totalMinutes%60)%10)
}

func degToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func radToDeg(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

func normalizeDeg(deg float64) float64 {
	res := math.Mod(deg, 360.0)
	if res < 0 {
		res += 360.0
	}
	return res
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
