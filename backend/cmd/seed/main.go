package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/config"
	pgRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/postgres"
	"golang.org/x/crypto/bcrypt"
)

const demoPassword = "DemoMasjidGo123!"

// Fixed deterministic UUIDs for idempotent seeding
var (
	// System user (already seeded in 000001_init_schema.up.sql)
	idSystemUser = uuid.MustParse("00000000-0000-7000-8000-000000000001")

	// Users
	idAdminPusat       = uuid.MustParse("10000000-0000-7000-8000-000000000001")
	idTakmirAgung      = uuid.MustParse("10000000-0000-7000-8000-000000000002")
	idTakmirZayed      = uuid.MustParse("10000000-0000-7000-8000-000000000003")
	idTakmirAlIkhlas   = uuid.MustParse("10000000-0000-7000-8000-000000000004")
	idJamaahBudi       = uuid.MustParse("10000000-0000-7000-8000-000000000005")
	idJamaahSiti       = uuid.MustParse("10000000-0000-7000-8000-000000000006")
	idJamaahAhmad      = uuid.MustParse("10000000-0000-7000-8000-000000000007")
	idJamaahBlocked    = uuid.MustParse("10000000-0000-7000-8000-000000000008")
	idJamaahUnverified = uuid.MustParse("10000000-0000-7000-8000-000000000009")

	// Mosques
	idMosqueAgung     = uuid.MustParse("20000000-0000-7000-8000-000000000001")
	idMosqueZayed     = uuid.MustParse("20000000-0000-7000-8000-000000000002")
	idMosqueFatimah   = uuid.MustParse("20000000-0000-7000-8000-000000000003")
	idMosqueAlIkhlas  = uuid.MustParse("20000000-0000-7000-8000-000000000004")
	idMosqueNurulHuda = uuid.MustParse("20000000-0000-7000-8000-000000000005")

	// Donation Campaigns
	idDonCampAgungRenov    = uuid.MustParse("30000000-0000-7000-8000-000000000001")
	idDonCampZayedAir      = uuid.MustParse("30000000-0000-7000-8000-000000000002")
	idDonCampFatimahTahfidz = uuid.MustParse("30000000-0000-7000-8000-000000000003")
	idDonCampAgungYatim    = uuid.MustParse("30000000-0000-7000-8000-000000000004")

	// Events (Kajian)
	idEventSubuhKahfi   = uuid.MustParse("40000000-0000-7000-8000-000000000001")
	idEventMuamalah     = uuid.MustParse("40000000-0000-7000-8000-000000000002")
	idEventTahsin       = uuid.MustParse("40000000-0000-7000-8000-000000000003")
	idEventAkbarPast    = uuid.MustParse("40000000-0000-7000-8000-000000000004")

	// Voucher Campaigns
	idVouchKajianSubuh   = uuid.MustParse("50000000-0000-7000-8000-000000000001")
	idVouchJumatZayed    = uuid.MustParse("50000000-0000-7000-8000-000000000002")
	idVouchJumatFatimah  = uuid.MustParse("50000000-0000-7000-8000-000000000003")
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}

	db, err := pgRepo.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("Gagal terhubung ke PostgreSQL: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	log.Println("Menjalankan AutoMigrate untuk memastikan skema database terkini (000001-000008)...")
	if err := pgRepo.AutoMigrate(ctx, db.Pool); err != nil {
		log.Fatalf("AutoMigrate gagal: %v", err)
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Gagal membuat bcrypt hash: %v", err)
	}
	passwordHash := string(hashBytes)

	log.Println("Memulai proses seed data demo MasjidGo (area Surakarta/Solo)...")

	if err := seedUsers(ctx, db.Pool, passwordHash); err != nil {
		log.Fatalf("Seed users gagal: %v", err)
	}
	if err := seedMosques(ctx, db.Pool); err != nil {
		log.Fatalf("Seed mosques gagal: %v", err)
	}
	if err := seedDonationsAndLedger(ctx, db.Pool); err != nil {
		log.Fatalf("Seed donations & ledger gagal: %v", err)
	}
	if err := seedEvents(ctx, db.Pool); err != nil {
		log.Fatalf("Seed events gagal: %v", err)
	}
	if err := seedVouchers(ctx, db.Pool); err != nil {
		log.Fatalf("Seed vouchers gagal: %v", err)
	}
	if err := seedOperationalLedger(ctx, db.Pool); err != nil {
		log.Fatalf("Seed operational ledger gagal: %v", err)
	}
	if err := seedNotifications(ctx, db.Pool); err != nil {
		log.Fatalf("Seed notifications gagal: %v", err)
	}

	log.Println("Seed data demo MasjidGo selesai dengan sukses (100% idempoten)!")
}

func seedUsers(ctx context.Context, pool *pgxpool.Pool, passwordHash string) error {
	now := time.Now().UTC()
	users := []struct {
		id         uuid.UUID
		phone      string
		email      string
		name       string
		role       string
		status     string
		verifiedAt *time.Time
		lat        float64
		lng        float64
	}{
		{idAdminPusat, "+6281100000001", "admin@masjidgo.id", "Admin Pusat MasjidGo", "admin", "active", &now, -7.5666, 110.8167},
		{idTakmirAgung, "+6281100000002", "takmir.agung@masjidgo.id", "H. Muhammad Ridwan (Takmir Masjid Agung)", "jamaah", "active", &now, -7.5755, 110.8262},
		{idTakmirZayed, "+6281100000003", "takmir.sheikhzayed@masjidgo.id", "Ustadz Hanif Prasetyo (Takmir Sheikh Zayed)", "jamaah", "active", &now, -7.5530, 110.8295},
		{idTakmirAlIkhlas, "+6281100000004", "takmir.alikhlas@masjidgo.id", "Bapak Hendra Wijaya (Takmir Al-Ikhlas)", "jamaah", "active", &now, -7.5593, 110.8542},
		{idJamaahBudi, "+6281200000001", "budi.santoso@masjidgo.id", "Budi Santoso", "jamaah", "active", &now, -7.5712, 110.8210},
		{idJamaahSiti, "+6281200000002", "siti.aminah@masjidgo.id", "Siti Aminah", "jamaah", "active", &now, -7.5680, 110.8050},
		{idJamaahAhmad, "+6281200000003", "ahmad.fauzi@masjidgo.id", "Ahmad Fauzi", "jamaah", "active", &now, -7.5580, 110.8350},
		{idJamaahBlocked, "+6281200000004", "jamaah.blocked@masjidgo.id", "Akun Jamaah Nonaktif (Uji Blokir)", "jamaah", "blocked", &now, -7.5650, 110.8200},
		{idJamaahUnverified, "+6281200000005", "jamaah.unverified@masjidgo.id", "Rizky Pratama (Belum Verifikasi Email)", "jamaah", "active", nil, -7.5620, 110.8180},
	}

	const qFind = `SELECT id FROM users WHERE email = $1 OR phone = $2 LIMIT 1;`
	const qUpsert = `
		INSERT INTO users (id, phone, email, name, password_hash, system_role, status, email_verified_at, last_lat, last_lng)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			password_hash = EXCLUDED.password_hash,
			system_role = EXCLUDED.system_role,
			status = EXCLUDED.status,
			email_verified_at = EXCLUDED.email_verified_at,
			last_lat = EXCLUDED.last_lat,
			last_lng = EXCLUDED.last_lng;
	`
	for i := range users {
		u := &users[i]
		var existingID uuid.UUID
		if err := pool.QueryRow(ctx, qFind, u.email, u.phone).Scan(&existingID); err == nil {
			// Reuse existing ID so downstream FKs stay consistent
			switch u.id {
			case idAdminPusat:
				idAdminPusat = existingID
			case idTakmirAgung:
				idTakmirAgung = existingID
			case idTakmirZayed:
				idTakmirZayed = existingID
			case idTakmirAlIkhlas:
				idTakmirAlIkhlas = existingID
			case idJamaahBudi:
				idJamaahBudi = existingID
			case idJamaahSiti:
				idJamaahSiti = existingID
			case idJamaahAhmad:
				idJamaahAhmad = existingID
			case idJamaahBlocked:
				idJamaahBlocked = existingID
			case idJamaahUnverified:
				idJamaahUnverified = existingID
			}
			u.id = existingID
		}
		if _, err := pool.Exec(ctx, qUpsert, u.id, u.phone, u.email, u.name, passwordHash, u.role, u.status, u.verifiedAt, u.lat, u.lng); err != nil {
			return fmt.Errorf("user %s: %w", u.email, err)
		}
	}
	log.Printf("  -> %d akun pengguna berhasil di-seed.", len(users))
	return nil
}

func seedMosques(ctx context.Context, pool *pgxpool.Pool) error {
	now := time.Now().UTC()
	mosques := []struct {
		id      uuid.UUID
		name    string
		slug    string
		address string
		lat     float64
		lng     float64
		status  string
		qrisRef string
	}{
		{
			idMosqueAgung,
			"Masjid Agung Keraton Surakarta",
			"masjid-agung-surakarta",
			"Jl. Masjid No. 1, Kauman, Kec. Ps. Kliwon, Kota Surakarta, Jawa Tengah 57122",
			-7.575489, 110.826152, "verified", "XENDIT-QRIS-MAGUNG-SLO",
		},
		{
			idMosqueZayed,
			"Masjid Raya Sheikh Zayed Solo",
			"masjid-raya-sheikh-zayed-solo",
			"Jl. Ahmad Yani No. 128, Gilingan, Kec. Banjarsari, Kota Surakarta, Jawa Tengah 57134",
			-7.552968, 110.829524, "verified", "XENDIT-QRIS-ZAYED-SLO",
		},
		{
			idMosqueFatimah,
			"Masjid Fatimah Laweyan",
			"masjid-fatimah-laweyan",
			"Jl. Dr. Rajiman No. 412, Laweyan, Kec. Laweyan, Kota Surakarta, Jawa Tengah 57148",
			-7.572145, 110.799812, "verified", "XENDIT-QRIS-FATIMAH-SLO",
		},
		{
			idMosqueAlIkhlas,
			"Masjid Al-Ikhlas Jebres",
			"masjid-al-ikhlas-jebres",
			"Jl. Ir. Sutami No. 56, Jebres, Kec. Jebres, Kota Surakarta, Jawa Tengah 57126",
			-7.559342, 110.854211, "pending", "",
		},
		{
			idMosqueNurulHuda,
			"Musholla Nurul Huda Kartasura",
			"musholla-nurul-huda-kartasura",
			"Jl. Ahmad Yani Km 10, Pabelan, Kec. Kartasura, Kab. Sukoharjo, Jawa Tengah 57169",
			-7.556821, 110.768914, "pending", "",
		},
	}

	const qFindMosque = `SELECT id FROM mosques WHERE slug = $1 LIMIT 1;`
	const qMosque = `
		INSERT INTO mosques (id, name, slug, address, lat, lng, status, qris_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''))
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			address = EXCLUDED.address,
			lat = EXCLUDED.lat,
			lng = EXCLUDED.lng,
			status = EXCLUDED.status,
			qris_ref = EXCLUDED.qris_ref;
	`
	for i := range mosques {
		m := &mosques[i]
		var existingID uuid.UUID
		if err := pool.QueryRow(ctx, qFindMosque, m.slug).Scan(&existingID); err == nil {
			switch m.id {
			case idMosqueAgung:
				idMosqueAgung = existingID
			case idMosqueZayed:
				idMosqueZayed = existingID
			case idMosqueFatimah:
				idMosqueFatimah = existingID
			case idMosqueAlIkhlas:
				idMosqueAlIkhlas = existingID
			case idMosqueNurulHuda:
				idMosqueNurulHuda = existingID
			}
			m.id = existingID
		}
		if _, err := pool.Exec(ctx, qMosque, m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qrisRef); err != nil {
			return fmt.Errorf("mosque %s: %w", m.slug, err)
		}
	}

	members := []struct {
		id       uuid.UUID
		mosqueID uuid.UUID
		userID   uuid.UUID
		role     string
	}{
		{uuid.MustParse("21000000-0000-7000-8000-000000000001"), idMosqueAgung, idTakmirAgung, "owner"},
		{uuid.MustParse("21000000-0000-7000-8000-000000000002"), idMosqueZayed, idTakmirZayed, "owner"},
		{uuid.MustParse("21000000-0000-7000-8000-000000000003"), idMosqueFatimah, idTakmirAgung, "owner"},
		{uuid.MustParse("21000000-0000-7000-8000-000000000004"), idMosqueAlIkhlas, idTakmirAlIkhlas, "owner"},
		{uuid.MustParse("21000000-0000-7000-8000-000000000005"), idMosqueNurulHuda, idTakmirAlIkhlas, "owner"},
	}

	const qMember = `
		INSERT INTO mosque_members (id, mosque_id, user_id, member_role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (mosque_id, user_id) DO UPDATE SET member_role = EXCLUDED.member_role;
	`
	for _, mb := range members {
		if _, err := pool.Exec(ctx, qMember, mb.id, mb.mosqueID, mb.userID, mb.role); err != nil {
			return fmt.Errorf("mosque_member: %w", err)
		}
	}

	verifications := []struct {
		id         uuid.UUID
		mosqueID   uuid.UUID
		skURL      string
		dmiNumber  string
		status     string
		reviewedBy *uuid.UUID
		reviewNote *string
		reviewedAt *time.Time
	}{
		{
			uuid.MustParse("22000000-0000-7000-8000-000000000001"),
			idMosqueAgung, "kyc/sk-masjid-agung-surakarta.pdf", "DMI-3372-01-0001",
			"approved", &idAdminPusat, strPtr("Dokumen SK Takmir dan nomor registrasi DMI Surakarta terverifikasi."), &now,
		},
		{
			uuid.MustParse("22000000-0000-7000-8000-000000000002"),
			idMosqueZayed, "kyc/sk-masjid-sheikh-zayed-solo.pdf", "DMI-3372-02-0042",
			"approved", &idAdminPusat, strPtr("Terverifikasi resmi sebagai masjid raya percontohan."), &now,
		},
		{
			uuid.MustParse("22000000-0000-7000-8000-000000000003"),
			idMosqueFatimah, "kyc/sk-masjid-fatimah-laweyan.pdf", "DMI-3372-03-0088",
			"approved", &idAdminPusat, strPtr("SK pengurus lengkap dan valid."), &now,
		},
		{
			uuid.MustParse("22000000-0000-7000-8000-000000000004"),
			idMosqueAlIkhlas, "kyc/sk-masjid-al-ikhlas-jebres.pdf", "DMI-3372-04-0115",
			"submitted", nil, nil, nil,
		},
		{
			uuid.MustParse("22000000-0000-7000-8000-000000000005"),
			idMosqueNurulHuda, "kyc/sk-musholla-nurul-huda-kartasura.pdf", "DMI-3311-05-0029",
			"rejected", &idAdminPusat, strPtr("Dokumen SK Takmir buram dan stempel DMI kecamatan belum terlihat. Mohon unggah ulang scan PDF yang jelas."), &now,
		},
	}

	const qVerif = `
		INSERT INTO mosque_verifications (id, mosque_id, sk_document_url, dmi_number, status, reviewed_by, review_note, reviewed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (mosque_id) DO UPDATE SET
			sk_document_url = EXCLUDED.sk_document_url,
			dmi_number = EXCLUDED.dmi_number,
			status = EXCLUDED.status,
			reviewed_by = EXCLUDED.reviewed_by,
			review_note = EXCLUDED.review_note,
			reviewed_at = EXCLUDED.reviewed_at;
	`
	for _, v := range verifications {
		if _, err := pool.Exec(ctx, qVerif, v.id, v.mosqueID, v.skURL, v.dmiNumber, v.status, v.reviewedBy, v.reviewNote, v.reviewedAt); err != nil {
			return fmt.Errorf("verification: %w", err)
		}
	}

	log.Printf("  -> %d masjid dan data KYC berhasil di-seed.", len(mosques))
	return nil
}

func seedDonationsAndLedger(ctx context.Context, pool *pgxpool.Pool) error {
	campaigns := []struct {
		id        uuid.UUID
		mosqueID  uuid.UUID
		title     string
		target    int64
		collected int64
		status    string
	}{
		{idDonCampAgungRenov, idMosqueAgung, "Renovasi Atap Pendopo & Karpet Utama Masjid Agung", 50000000, 2500000, "active"},
		{idDonCampZayedAir, idMosqueZayed, "Pengadaan Air Minum & Layanan Jamaah Lansia", 20000000, 14000000, "active"},
		{idDonCampFatimahTahfidz, idMosqueFatimah, "Beasiswa Santri Tahfidz & TPA Laweyan", 15000000, 13800000, "active"},
		{idDonCampAgungYatim, idMosqueAgung, "Santunan Yatim Piatu & Dhuafa Kauman 1447H", 10000000, 10000000, "completed"},
	}

	const qCamp = `
		INSERT INTO donation_campaigns (id, mosque_id, title, target_amount, collected_amount, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			target_amount = EXCLUDED.target_amount,
			collected_amount = EXCLUDED.collected_amount,
			status = EXCLUDED.status;
	`
	for _, c := range campaigns {
		if _, err := pool.Exec(ctx, qCamp, c.id, c.mosqueID, c.title, c.target, c.collected, c.status); err != nil {
			return fmt.Errorf("donation campaign %s: %w", c.title, err)
		}
	}

	now := time.Now().UTC()
	tMinus := func(hours int) time.Time { return now.Add(-time.Duration(hours) * time.Hour) }

	donations := []struct {
		id         uuid.UUID
		campaignID uuid.UUID
		mosqueID   uuid.UUID
		userID     *uuid.UUID
		amount     int64
		status     string
		createdAt  time.Time
		paidAt     *time.Time
		xenditRef  string
		ledgerID   uuid.UUID
	}{
		// Campaign 1 (Agung Renov - paid total 2,500,000)
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000001"), idDonCampAgungRenov, idMosqueAgung, &idJamaahBudi,
			1500000, "paid", tMinus(72), ptrTime(tMinus(72)), "qr_xendit_solo_001", uuid.MustParse("61000000-0000-7000-8000-000000000001"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000002"), idDonCampAgungRenov, idMosqueAgung, nil, // Anonim
			1000000, "paid", tMinus(48), ptrTime(tMinus(48)), "qr_xendit_solo_002", uuid.MustParse("61000000-0000-7000-8000-000000000002"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000003"), idDonCampAgungRenov, idMosqueAgung, &idJamaahSiti,
			250000, "pending", tMinus(1), nil, "qr_xendit_solo_003", uuid.Nil,
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000004"), idDonCampAgungRenov, idMosqueAgung, &idJamaahAhmad,
			500000, "expired", tMinus(96), nil, "qr_xendit_solo_004", uuid.Nil,
		},
		// Campaign 2 (Zayed Air - paid total 14,000,000)
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000005"), idDonCampZayedAir, idMosqueZayed, &idJamaahSiti,
			5000000, "paid", tMinus(120), ptrTime(tMinus(120)), "qr_xendit_solo_005", uuid.MustParse("61000000-0000-7000-8000-000000000003"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000006"), idDonCampZayedAir, idMosqueZayed, &idJamaahAhmad,
			4000000, "paid", tMinus(84), ptrTime(tMinus(84)), "qr_xendit_solo_006", uuid.MustParse("61000000-0000-7000-8000-000000000004"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000007"), idDonCampZayedAir, idMosqueZayed, nil, // Anonim
			5000000, "paid", tMinus(36), ptrTime(tMinus(36)), "qr_xendit_solo_007", uuid.MustParse("61000000-0000-7000-8000-000000000005"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000008"), idDonCampZayedAir, idMosqueZayed, &idJamaahBudi,
			100000, "pending", tMinus(2), nil, "qr_xendit_solo_008", uuid.Nil,
		},
		// Campaign 3 (Fatimah Tahfidz - paid total 13,800,000)
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000009"), idDonCampFatimahTahfidz, idMosqueFatimah, &idJamaahBudi,
			6800000, "paid", tMinus(144), ptrTime(tMinus(144)), "qr_xendit_solo_009", uuid.MustParse("61000000-0000-7000-8000-000000000006"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000010"), idDonCampFatimahTahfidz, idMosqueFatimah, nil, // Anonim
			7000000, "paid", tMinus(60), ptrTime(tMinus(60)), "qr_xendit_solo_010", uuid.MustParse("61000000-0000-7000-8000-000000000007"),
		},
		// Campaign 4 (Agung Yatim Completed - paid total 10,000,000)
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000011"), idDonCampAgungYatim, idMosqueAgung, &idJamaahAhmad,
			5000000, "paid", tMinus(240), ptrTime(tMinus(240)), "qr_xendit_solo_011", uuid.MustParse("61000000-0000-7000-8000-000000000008"),
		},
		{
			uuid.MustParse("31000000-0000-7000-8000-000000000012"), idDonCampAgungYatim, idMosqueAgung, &idJamaahSiti,
			5000000, "paid", tMinus(216), ptrTime(tMinus(216)), "qr_xendit_solo_012", uuid.MustParse("61000000-0000-7000-8000-000000000009"),
		},
	}

	const qDon = `
		INSERT INTO donations (id, campaign_id, user_id, amount, channel, status, idempotency_key, created_at, paid_at)
		VALUES ($1, $2, $3, $4, 'qris', $5, $6, $7, $8)
		ON CONFLICT (id) DO NOTHING;
	`
	const qPayTx = `
		INSERT INTO payment_transactions (id, donation_id, gateway_provider, gateway_ref, gross_amount, fee_amount, net_amount)
		VALUES ($1, $2, 'xendit', $3, $4, $5, $6)
		ON CONFLICT (donation_id) DO NOTHING;
	`
	const qWebhook = `
		INSERT INTO webhook_events (id, provider, event_id, payload_hash, payload, process_status, received_at)
		VALUES ($1, 'xendit', $2, $3, $4, 'processed', $5)
		ON CONFLICT (provider, event_id) DO NOTHING;
	`
	const qLedger = `
		INSERT INTO ledger_entries (id, mosque_id, direction, source, amount, donation_id, created_by, entry_date, note)
		VALUES ($1, $2, 'in', 'donation', $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO NOTHING;
	`

	for i, d := range donations {
		idemKey := fmt.Sprintf("seed-xendit-idem-%03d", i+1)
		if _, err := pool.Exec(ctx, qDon, d.id, d.campaignID, d.userID, d.amount, d.status, idemKey, d.createdAt, d.paidAt); err != nil {
			return fmt.Errorf("donation %s: %w", d.xenditRef, err)
		}

		payTxID := uuid.MustParse(fmt.Sprintf("32000000-0000-7000-8000-%012d", i+1))
		fee := int64(float64(d.amount) * 0.007) // 0.7% QRIS MDR
		net := d.amount - fee
		if _, err := pool.Exec(ctx, qPayTx, payTxID, d.id, d.xenditRef, d.amount, fee, net); err != nil {
			return fmt.Errorf("payment_transaction %s: %w", d.xenditRef, err)
		}

		if d.status == "paid" {
			whID := uuid.MustParse(fmt.Sprintf("33000000-0000-7000-8000-%012d", i+1))
			eventID := fmt.Sprintf("qrpy_%s", d.xenditRef)
			rawPayload, _ := json.Marshal(map[string]interface{}{
				"event":       "qr.payment",
				"api_version": "2022-07-31",
				"data": map[string]interface{}{
					"id":           eventID,
					"reference_id": d.xenditRef,
					"amount":       d.amount,
					"status":       "COMPLETED",
					"channel_code": "ID_DANA",
				},
			})
			sum := sha256.Sum256(rawPayload)
			payloadHash := hex.EncodeToString(sum[:])

			if _, err := pool.Exec(ctx, qWebhook, whID, eventID, payloadHash, rawPayload, *d.paidAt); err != nil {
				return fmt.Errorf("webhook_event %s: %w", eventID, err)
			}

			note := fmt.Sprintf("Donasi online via xendit (Ref: %s)", d.xenditRef)
			entryDate := d.paidAt.Format("2006-01-02")
			if _, err := pool.Exec(ctx, qLedger, d.ledgerID, d.mosqueID, net, d.id, idSystemUser, entryDate, note); err != nil {
				return fmt.Errorf("ledger donation %s: %w", d.xenditRef, err)
			}
		}
	}

	log.Printf("  -> %d kampanye donasi & %d transaksi Xendit QRIS berhasil di-seed.", len(campaigns), len(donations))
	return nil
}

func seedEvents(ctx context.Context, pool *pgxpool.Pool) error {
	now := time.Now().UTC()
	events := []struct {
		id       uuid.UUID
		mosqueID uuid.UUID
		title    string
		speaker  string
		startsAt time.Time
		quota    int
		status   string
	}{
		{
			idEventSubuhKahfi, idMosqueAgung,
			"Kajian Subuh: Tadabbur Surat Al-Kahfi",
			"Ustadz Dr. Muhammad Hidayat, Lc., M.A.",
			now.Add(48 * time.Hour), 100, "published",
		},
		{
			idEventMuamalah, idMosqueZayed,
			"Bedah Buku Fiqih Muamalah Kontemporer",
			"Ustadz H. Ahmad Zaini, M.Ag.",
			now.Add(120 * time.Hour), 3, "published", // Hampir penuh (2/3 terisi)
		},
		{
			idEventTahsin, idMosqueFatimah,
			"Workshop Tahsin & Tajwid Bersanad",
			"Ustadz Qori Abdul Rahman",
			now.Add(168 * time.Hour), 2, "published", // Kuota habis (2/2 terisi)
		},
		{
			idEventAkbarPast, idMosqueAgung,
			"Kajian Akbar Menyambut Ramadhan 1447H",
			"K.H. Abdul Karim Al-Hafidz",
			now.Add(-168 * time.Hour), 200, "closed", // Sudah lewat
		},
	}

	const qEvent = `
		INSERT INTO events (id, mosque_id, title, speaker, starts_at, quota, status, moderation_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'ok')
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			speaker = EXCLUDED.speaker,
			starts_at = EXCLUDED.starts_at,
			quota = EXCLUDED.quota,
			status = EXCLUDED.status;
	`
	for _, e := range events {
		if _, err := pool.Exec(ctx, qEvent, e.id, e.mosqueID, e.title, e.speaker, e.startsAt, e.quota, e.status); err != nil {
			return fmt.Errorf("event %s: %w", e.title, err)
		}
	}

	pastCheckin := now.Add(-167 * time.Hour)
	regs := []struct {
		id          uuid.UUID
		eventID     uuid.UUID
		userID      uuid.UUID
		secret      string
		status      string
		checkedInAt *time.Time
	}{
		// Kajian 1 (Kuota Tersedia - tiket aktif siap scan)
		{uuid.MustParse("41000000-0000-7000-8000-000000000001"), idEventSubuhKahfi, idJamaahBudi, "sec_evt_kahfi_budi_001", "registered", nil},
		{uuid.MustParse("41000000-0000-7000-8000-000000000002"), idEventSubuhKahfi, idJamaahSiti, "sec_evt_kahfi_siti_002", "registered", nil},
		// Kajian 2 (Hampir Penuh 2/3 - tiket aktif siap scan)
		{uuid.MustParse("41000000-0000-7000-8000-000000000003"), idEventMuamalah, idJamaahAhmad, "sec_evt_muamalah_ahmad_003", "registered", nil},
		{uuid.MustParse("41000000-0000-7000-8000-000000000004"), idEventMuamalah, idJamaahBudi, "sec_evt_muamalah_budi_004", "registered", nil},
		// Kajian 3 (Kuota Habis 2/2)
		{uuid.MustParse("41000000-0000-7000-8000-000000000005"), idEventTahsin, idJamaahSiti, "sec_evt_tahsin_siti_005", "registered", nil},
		{uuid.MustParse("41000000-0000-7000-8000-000000000006"), idEventTahsin, idJamaahAhmad, "sec_evt_tahsin_ahmad_006", "registered", nil},
		// Kajian 4 (Sudah lewat - status checked_in / scanned)
		{uuid.MustParse("41000000-0000-7000-8000-000000000007"), idEventAkbarPast, idJamaahBudi, "sec_evt_akbar_budi_007", "checked_in", &pastCheckin},
		{uuid.MustParse("41000000-0000-7000-8000-000000000008"), idEventAkbarPast, idJamaahSiti, "sec_evt_akbar_siti_008", "checked_in", &pastCheckin},
	}

	const qReg = `
		INSERT INTO event_registrations (id, event_id, user_id, ticket_secret, status, checked_in_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (event_id, user_id) DO NOTHING;
	`
	for _, r := range regs {
		if _, err := pool.Exec(ctx, qReg, r.id, r.eventID, r.userID, r.secret, r.status, r.checkedInAt); err != nil {
			return fmt.Errorf("event registration: %w", err)
		}
	}

	log.Printf("  -> %d jadwal kajian & %d RSVP jamaah berhasil di-seed.", len(events), len(regs))
	return nil
}

func seedVouchers(ctx context.Context, pool *pgxpool.Pool) error {
	now := time.Now().UTC()
	opensAt := now.Add(-24 * time.Hour)

	vouchers := []struct {
		id           uuid.UUID
		mosqueID     uuid.UUID
		eventID      *uuid.UUID
		title        string
		sponsorName  string
		quotaTotal   int
		quotaClaimed int
	}{
		{
			idVouchKajianSubuh, idMosqueAgung, &idEventSubuhKahfi,
			"Kupon Sarapan Pagi Jamaah Kajian Subuh", "Warung Soto Gading Solo", 50, 2,
		},
		{
			idVouchJumatZayed, idMosqueZayed, nil, // Standalone
			"Nasi Kotak Jumat Berkah Masjid Sheikh Zayed", "Dapur Berkah Surakarta", 100, 2,
		},
		{
			idVouchJumatFatimah, idMosqueFatimah, nil, // Standalone
			"Paket Takjil & Minuman Sehat Laweyan", "Komunitas Pengusaha Muslim Solo", 40, 1,
		},
	}

	const qCamp = `
		INSERT INTO voucher_campaigns (id, mosque_id, event_id, title, sponsor_name, quota_total, quota_claimed, claim_opens_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'open')
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			sponsor_name = EXCLUDED.sponsor_name,
			quota_total = EXCLUDED.quota_total,
			quota_claimed = EXCLUDED.quota_claimed,
			status = EXCLUDED.status;
	`
	for _, v := range vouchers {
		if _, err := pool.Exec(ctx, qCamp, v.id, v.mosqueID, v.eventID, v.title, v.sponsorName, v.quotaTotal, v.quotaClaimed, opensAt); err != nil {
			return fmt.Errorf("voucher campaign %s: %w", v.title, err)
		}
	}

	redeemedTime := now.Add(-2 * time.Hour)
	claims := []struct {
		id         uuid.UUID
		campaignID uuid.UUID
		userID     uuid.UUID
		secret     string
		status     string
		redeemedBy *uuid.UUID
		redeemedAt *time.Time
	}{
		// Voucher Kajian Subuh: Budi (claimed - siap scan), Siti (redeemed)
		{uuid.MustParse("51000000-0000-7000-8000-000000000001"), idVouchKajianSubuh, idJamaahBudi, "sec_vch_subuh_budi_001", "claimed", nil, nil},
		{uuid.MustParse("51000000-0000-7000-8000-000000000002"), idVouchKajianSubuh, idJamaahSiti, "sec_vch_subuh_siti_002", "redeemed", &idTakmirAgung, &redeemedTime},
		// Voucher Standalone Sheikh Zayed: Ahmad (claimed - siap scan), Budi (redeemed)
		{uuid.MustParse("51000000-0000-7000-8000-000000000003"), idVouchJumatZayed, idJamaahAhmad, "sec_vch_zayed_ahmad_003", "claimed", nil, nil},
		{uuid.MustParse("51000000-0000-7000-8000-000000000004"), idVouchJumatZayed, idJamaahBudi, "sec_vch_zayed_budi_004", "redeemed", &idTakmirZayed, &redeemedTime},
		// Voucher Standalone Fatimah: Siti (claimed - siap scan)
		{uuid.MustParse("51000000-0000-7000-8000-000000000005"), idVouchJumatFatimah, idJamaahSiti, "sec_vch_fatimah_siti_005", "claimed", nil, nil},
	}

	const qClaim = `
		INSERT INTO voucher_claims (id, campaign_id, user_id, voucher_secret, status, redeemed_by, redeemed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (campaign_id, user_id) DO NOTHING;
	`
	for _, c := range claims {
		if _, err := pool.Exec(ctx, qClaim, c.id, c.campaignID, c.userID, c.secret, c.status, c.redeemedBy, c.redeemedAt); err != nil {
			return fmt.Errorf("voucher claim: %w", err)
		}
	}

	log.Printf("  -> %d program voucher & %d klaim voucher berhasil di-seed.", len(vouchers), len(claims))
	return nil
}

func seedOperationalLedger(ctx context.Context, pool *pgxpool.Pool) error {
	now := time.Now().UTC()
	dayMinus := func(days int) string { return now.AddDate(0, 0, -days).Format("2006-01-02") }

	entries := []struct {
		id        uuid.UUID
		mosqueID  uuid.UUID
		direction string
		source    string
		amount    int64
		createdBy uuid.UUID
		entryDate string
		note      string
	}{
		// Masjid Agung Surakarta (Tromol & Pengeluaran)
		{uuid.MustParse("62000000-0000-7000-8000-000000000001"), idMosqueAgung, "in", "tromol", 3250000, idTakmirAgung, dayMinus(10), "Infaq Tromol Sholat Jumat Pekan 1"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000002"), idMosqueAgung, "in", "tromol", 3850000, idTakmirAgung, dayMinus(3), "Infaq Tromol Sholat Jumat Pekan 2"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000003"), idMosqueAgung, "out", "expense", 1450000, idTakmirAgung, dayMinus(8), "Pembayaran Listrik PLN & Air PDAM Bulanan"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000004"), idMosqueAgung, "out", "expense", 1200000, idTakmirAgung, dayMinus(5), "Honorarium Khotib, Imam & Kebersihan Masjid"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000005"), idMosqueAgung, "out", "expense", 2500000, idTakmirAgung, dayMinus(2), "Penyaluran Santunan Yatim Piatu Kauman"},

		// Masjid Raya Sheikh Zayed Solo
		{uuid.MustParse("62000000-0000-7000-8000-000000000006"), idMosqueZayed, "in", "tromol", 6400000, idTakmirZayed, dayMinus(7), "Infaq Kotak Amal Pengunjung Akhir Pekan"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000007"), idMosqueZayed, "out", "expense", 2800000, idTakmirZayed, dayMinus(4), "Perawatan AC Sentral & Kebersihan Karpet"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000008"), idMosqueZayed, "out", "expense", 1750000, idTakmirZayed, dayMinus(1), "Pengadaan Galon Air Minum & Gelas Ramah Lingkungan"},

		// Masjid Fatimah Laweyan
		{uuid.MustParse("62000000-0000-7000-8000-000000000009"), idMosqueFatimah, "in", "tromol", 2100000, idTakmirAgung, dayMinus(6), "Infaq Tromol Majelis Taklim Ibu-ibu Laweyan"},
		{uuid.MustParse("62000000-0000-7000-8000-000000000010"), idMosqueFatimah, "out", "expense", 950000, idTakmirAgung, dayMinus(3), "Pembelian Buku Iqra & Perlengkapan TPA"},
	}

	const qLedger = `
		INSERT INTO ledger_entries (id, mosque_id, direction, source, amount, created_by, entry_date, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO NOTHING;
	`
	for _, e := range entries {
		if _, err := pool.Exec(ctx, qLedger, e.id, e.mosqueID, e.direction, e.source, e.amount, e.createdBy, e.entryDate, e.note); err != nil {
			return fmt.Errorf("ledger operational %s: %w", e.id, err)
		}
	}

	log.Printf("  -> %d entri buku kas operasional (tromol & pengeluaran) berhasil di-seed.", len(entries))
	return nil
}

func seedNotifications(ctx context.Context, pool *pgxpool.Pool) error {
	now := time.Now().UTC()
	notifs := []struct {
		id       uuid.UUID
		userID   uuid.UUID
		template string
		payload  string
	}{
		{
			uuid.MustParse("70000000-0000-7000-8000-000000000001"), idJamaahBudi,
			"donation_paid", `{"title":"Donasi Berhasil","message":"Alhamdulillah, donasi Rp 1.500.000 untuk Masjid Agung Keraton Surakarta telah diterima via Xendit QRIS."}`,
		},
		{
			uuid.MustParse("70000000-0000-7000-8000-000000000002"), idJamaahSiti,
			"event_reminder", `{"title":"Pengingat Kajian Subuh","message":"Jangan lupa hadiri Kajian Subuh: Tadabbur Surat Al-Kahfi di Masjid Agung Surakarta."}`,
		},
	}

	const qNotif = `
		INSERT INTO notifications (id, user_id, channel, template, status, scheduled_at, payload)
		VALUES ($1, $2, 'in_app', $3, 'sent', $4, $5::jsonb)
		ON CONFLICT (id) DO NOTHING;
	`
	for _, n := range notifs {
		if _, err := pool.Exec(ctx, qNotif, n.id, n.userID, n.template, now, n.payload); err != nil {
			return fmt.Errorf("notification: %w", err)
		}
	}
	return nil
}

func strPtr(s string) *string       { return &s }
func ptrTime(t time.Time) *time.Time { return &t }
