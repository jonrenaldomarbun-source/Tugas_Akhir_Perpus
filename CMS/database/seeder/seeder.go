package seeder

import (
	"log"
	"time"

	"CMS/config"
	"CMS/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedAll(db *gorm.DB) error {
	log.Println("[Seeder] Memeriksa & menjalankan pengisian dataset awal...")

	if err := seedUsers(db); err != nil {
		return err
	}
	if err := EnsureAdminAccount(db); err != nil {
		return err
	}
	if err := EnsureDemoAuthAccounts(db); err != nil {
		return err
	}
	if err := seedCategories(db); err != nil {
		return err
	}
	if err := seedBooks(db); err != nil {
		return err
	}
	if err := seedDigitalCollections(db); err != nil {
		return err
	}
	if err := seedBookings(db); err != nil {
		return err
	}
	if err := seedVisitReservations(db); err != nil {
		return err
	}
	if err := seedAttendances(db); err != nil {
		return err
	}
	if err := seedSurveys(db); err != nil {
		return err
	}
	if err := seedMonthlyArchives(db); err != nil {
		return err
	}

	log.Println("[Seeder] Seluruh dataset awal berhasil diisi ke database.")
	return nil
}

// EnsureAdminAccount memastikan akun admin di database sesuai dengan konfigurasi .env (ADMIN_EMAIL & ADMIN_PASSWORD)
func EnsureAdminAccount(db *gorm.DB) error {
	adminEmail := config.AppConfig.AdminEmail
	adminPass := config.AppConfig.AdminPassword

	var admin model.User
	err := db.Where("role = ?", "admin").First(&admin).Error
	if err == gorm.ErrRecordNotFound {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		return db.Create(&model.User{
			Name:        "Pustakawan Admin",
			Email:       adminEmail,
			NipKtp:      "19880412 201101 1 003",
			Password:    string(hashedPassword),
			Role:        "admin",
			Institution: "BPK RI Perwakilan Provinsi Lampung",
			WhatsApp:    "0811790012",
		}).Error
	} else if err != nil {
		return err
	}

	needsEmailUpdate := admin.Email != adminEmail
	hasLegacyDefaultPass := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte("BPKLampung2026!")) == nil
	if needsEmailUpdate || hasLegacyDefaultPass {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		return db.Model(&admin).Updates(map[string]interface{}{
			"email":    adminEmail,
			"password": string(hashedPassword),
		}).Error
	}
	return nil
}

// EnsureDemoAuthAccounts memastikan tersedia 1 akun internal dan 1 akun eksternal siap login untuk pengujian
func EnsureDemoAuthAccounts(db *gorm.DB) error {
	demoPwd, err := bcrypt.GenerateFromPassword([]byte("DemoUser123"), 12)
	if err != nil {
		return err
	}

	demoAccounts := []model.User{
		{
			Name:            "Pegawai Demo BPK",
			Email:           "pegawai.demo@bpk.go.id",
			NipKtp:          "199501012022011001",
			Password:        string(demoPwd),
			Role:            model.UserTypeInternal,
			UserType:        model.UserTypeInternal,
			Institution:     "BPK RI Perwakilan Provinsi Lampung",
			UnitKerja:       "Subbagian Umum dan TI",
			IsEmailVerified: true,
			IsActive:        true,
		},
		{
			Name:            "Pengunjung Demo Publik",
			Email:           "publik.demo@gmail.com",
			Password:        string(demoPwd),
			Role:            model.UserTypeExternal,
			UserType:        model.UserTypeExternal,
			WhatsApp:        "081234567890",
			IsEmailVerified: true,
			IsActive:        true,
		},
	}

	for _, acc := range demoAccounts {
		var existing model.User
		err := db.Where("LOWER(email) = ?", acc.Email).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&acc).Error; err != nil {
				return err
			}
		} else if err == nil {
			// Pastikan akun demo tetap aktif dan terverifikasi
			db.Model(&existing).Updates(map[string]interface{}{
				"is_email_verified": true,
				"is_active":         true,
				"user_type":         acc.UserType,
			})
		}
	}
	return nil
}

func seedUsers(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(config.AppConfig.AdminPassword), bcrypt.DefaultCost)
	userPassword, _ := bcrypt.GenerateFromPassword([]byte("UserBPK2026!"), bcrypt.DefaultCost)

	users := []model.User{
		{
			Name:        "Pustakawan Admin",
			Email:       config.AppConfig.AdminEmail,
			NipKtp:      "19880412 201101 1 003",
			Password:    string(hashedPassword),
			Role:        "admin",
			Institution: "BPK RI Perwakilan Provinsi Lampung",
			WhatsApp:    "0811790012",
		},
		{
			Name:        "Rian Pratama, S.E., Ak., CA",
			Email:       "rian.pratama@bpk.go.id",
			NipKtp:      "19920815 201801 1 002",
			Password:    string(userPassword),
			Role:        "internal",
			Institution: "Pemeriksa Madya â€¢ BPK Lampung",
			WhatsApp:    "081278901122",
		},
		{
			Name:        "Ahmad Fauzi",
			Email:       "ahmad.fauzi@lampungprov.go.id",
			NipKtp:      "19850612 201001 1 005",
			Password:    string(userPassword),
			Role:        "external",
			Institution: "Inspektorat Provinsi Lampung",
			WhatsApp:    "085266778899",
		},
		{
			Name:        "Dr. Herman Santoso, M.Si",
			Email:       "herman.santoso@unila.ac.id",
			NipKtp:      "0014087102",
			Password:    string(userPassword),
			Role:        "external",
			Institution: "FEB Universitas Lampung",
			WhatsApp:    "081366992211",
		},
		{
			Name:        "nazmi",
			Email:       "super@bpk.go.id",
			NipKtp:      "457456456464",
			Password:    string(userPassword),
			Role:        "internal",
			Institution: "BPK RI Perwakilan Provinsi Lampung",
			WhatsApp:    "457456456464",
		},
		{
			Name:        "hahah",
			Email:       "haha@gmail.com",
			NipKtp:      "0808080808",
			Password:    string(userPassword),
			Role:        "external",
			Institution: "Umum",
			WhatsApp:    "0808080808",
		},
		{
			Name:        "Budi Santoso, S.E.",
			Email:       "budi.santoso@bpk.go.id",
			NipKtp:      "19950210 201903 1 004",
			Password:    string(userPassword),
			Role:        "internal",
			Institution: "BPK RI Perwakilan Lampung",
			WhatsApp:    "081234567890",
		},
	}

	for _, u := range users {
		if err := db.Create(&u).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d User awal berhasil dibuat (termasuk Admin).", len(users))
	return nil
}

func seedCategories(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.Category{}).Count(&count)
	if count > 0 {
		return nil
	}

	categories := []model.Category{
		{Code: "KEU", Name: "Keuangan", Description: "Koleksi terkait Keuangan Negara, Perbendaharaan, dan Akuntansi Sektor Publik"},
		{Code: "HKM", Name: "Hukum", Description: "Hukum Administrasi Negara, Regulasi Keuangan, Tipikor, dan Perundang-undangan"},
		{Code: "TI", Name: "Teknologi Informasi", Description: "Machine Learning, Big Data Analytics, Keamanan Siber, dan Database Pemerintahan"},
		{Code: "MNJ", Name: "Manajemen", Description: "Manajemen Risiko, SPIP, Tata Kelola Organisasi, dan Kepemimpinan Publik"},
		{Code: "AUD", Name: "Pemeriksaan & Audit", Description: "Audit Forensik, Investigasi Keuangan, Standar Pemeriksaan Keuangan Negara (SPKN)"},
		{Code: "LHP", Name: "Laporan Hasil Pemeriksaan", Description: "Publikasi LHP LKPD Pemerintah Daerah dan Kinerja Badan"},
		{Code: "TX", Name: "Perpajakan Daerah", Description: "Hukum Pajak, Retribusi Daerah, dan Kebijakan Fiskal"},
		{Code: "STAT", Name: "Statistika & Riset", Description: "Metodologi Riset Audit, Analisis Data Kuantitatif, dan Pengambilan Sampel"},
		{Code: "BPK", Name: "Tata Kelola BPK", Description: "Pedoman Teknis BPK, Sejarah, Buletin, dan Jurnal Pengawasan BPK RI"},
		{Code: "EKO", Name: "Ekonomi Pembangunan", Description: "Ekonomi Makro Sektor Publik, APBN/APBD, dan Kebijakan Pembangunan Daerah"},
		{Code: "REF", Name: "Referensi Umum", Description: "Kamus Hukum, Ensiklopedia, dan Literatur Bahasa Kedinasan"},
	}

	for _, c := range categories {
		if err := db.Create(&c).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Kategori resmi BPK berhasil dibuat.", len(categories))
	return nil
}

func seedBooks(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.Book{}).Count(&count)
	if count > 0 {
		return nil
	}

	books := BuildDefaultBooks(db)
	for _, b := range books {
		if err := db.Create(&b).Error; err != nil {
			return err
		}
	}
	
log.Printf("[Seeder] %d Buku fisik resmi dari daftar koleksi berhasil dibuat.", len(books))
	return nil
}


func seedDigitalCollections(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.DigitalCollection{}).Count(&count)
	if count > 0 {
		return nil
	}

	var catKeu, catHkm model.Category
	db.Where("code = ?", "KEU").First(&catKeu)
	db.Where("code = ?", "HKM").First(&catHkm)

	digitals := []model.DigitalCollection{
		{
			CategoryID:     catKeu.ID,
			CollectionType: "lhp",
			Title:          "LHP atas Laporan Keuangan Pemerintah Daerah (LKPD) Provinsi Lampung TA 2025",
			RegNumber:      "LHP-2025/LKPD-LPG/04",
			Author:         "BPK Perwakilan Provinsi Lampung",
			Synopsis:       "Laporan Hasil Pemeriksaan atas Laporan Keuangan Pemerintah Daerah Provinsi Lampung Tahun Anggaran 2025 memuat opini pemeriksaan, laporan realisasi anggaran, neraca, laporan arus kas, serta catatan atas laporan keuangan.",
			FilePath:       "/storage/pdf/LHP_LKPD_Lampung_2025.pdf",
			CoverThumbnail: "/storage/covers/thumb_lhp_2025.jpg",
			FileSize:       "24.6 MB",
			PageCount:      380,
			DownloadCount:  512,
		},
		{
			CategoryID:     catKeu.ID,
			CollectionType: "jurnal",
			Title:          "Jurnal Tata Kelola & Akuntabilitas Keuangan Negara Vol. 8 No. 2",
			RegNumber:      "JURNAL-BPK-2025/V8N2",
			Author:         "Pusat Penelitian BPK RI",
			Synopsis:       "Kumpulan naskah ilmiah hasil riset auditor dan akademisi mengenai efektivitas audit berbasis risiko, fraud prevention, dan pemanfaatan data analitik dalam audit LKPD.",
			FilePath:       "/storage/pdf/Jurnal_Akuntabilitas_Vol8.pdf",
			CoverThumbnail: "/storage/covers/thumb_jurnal_vol8.jpg",
			FileSize:       "8.2 MB",
			PageCount:      142,
			DownloadCount:  285,
		},
		{
			CategoryID:     catHkm.ID,
			CollectionType: "buletin",
			Title:          "Buletin Hukum Pengawasan Keuangan BPK Lampung Edisi Khusus 2026",
			RegNumber:      "BLT-HKM-LPG/2026-01",
			Author:         "Subbagian Hukum BPK Perwakilan Lampung",
			Synopsis:       "Rangkuman yurisprudensi dan telaah hukum atas sengketa perdata ganti rugi daerah, pelaksanaan putusan Majelis Tuntutan Ganti Rugi (TGR), dan penegakan integritas.",
			FilePath:       "/storage/pdf/Buletin_Hukum_Lampung_2026.pdf",
			CoverThumbnail: "/storage/covers/thumb_buletin_2026.jpg",
			FileSize:       "5.4 MB",
			PageCount:      88,
			DownloadCount:  190,
		},
	}

	for _, d := range digitals {
		if err := db.Create(&d).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Koleksi digital PDF berhasil dibuat.", len(digitals))
	return nil
}

func seedBookings(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.Booking{}).Count(&count)
	if count > 0 {
		return nil
	}

	var bookSPKN, bookAuditForensik, bookHukumIndo, bookML, bookPajak, bookSAP, bookSPIP, bookTipikor, bookInvestigasi, bookCyber model.Book
	db.Where("bmn_code = ?", "4102").First(&bookSPKN)
	db.Where("bmn_code = ?", "3089").First(&bookAuditForensik)
	db.Where("bmn_code = ?", "2339").First(&bookHukumIndo)
	db.Where("bmn_code = ?", "301.20").First(&bookML)
	db.Where("bmn_code = ?", "301.08").First(&bookPajak)
	db.Where("bmn_code = ?", "301.05").First(&bookSAP)
	db.Where("bmn_code = ?", "301.25").First(&bookSPIP)
	db.Where("bmn_code = ?", "301.14").First(&bookTipikor)
	db.Where("bmn_code = ?", "301.02").First(&bookInvestigasi)
	db.Where("bmn_code = ?", "301.30").First(&bookCyber)

	now := time.Now()
	retNazmi := time.Date(2026, 11, 18, 3, 21, 0, 0, time.Local)
	retHaha := time.Date(2026, 10, 10, 13, 33, 0, 0, time.Local)
	retHerman := time.Date(2026, 11, 4, 10, 15, 0, 0, time.Local)
	retBudi := time.Date(2026, 11, 1, 14, 20, 0, 0, time.Local)
	retWahyu := time.Date(2026, 11, 14, 11, 5, 0, 0, time.Local)

	bookings := []model.Booking{
		// 1. Sedang Dipinjam (Row 1 HTML) - Rian Pratama
		{
			BookingCode:   "BK-20261102-001",
			BookID:        bookSPKN.ID,
			BorrowerName:  "Rian Pratama",
			BorrowerPhone: "081278901122",
			BorrowerEmail: "rian.pratama@bpk.go.id",
			BorrowDate:    time.Date(2026, 11, 2, 8, 30, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 23, 23, 59, 59, 0, time.Local), // 21 Hari
			ReceiptNumber: "STT-BPK-2026/11/001",
			Status:        "borrowed",
			Notes:         "Sirkulasi resmi auditor Madya",
		},
		// 2. Lewat 21 Hari / Overdue (Row 2 HTML) - Ahmad Fauzi
		{
			BookingCode:   "BK-20261020-002",
			BookID:        bookAuditForensik.ID,
			BorrowerName:  "Ahmad Fauzi",
			BorrowerPhone: "085266778899",
			BorrowerEmail: "ahmad.fauzi@lampungprov.go.id",
			BorrowDate:    time.Date(2026, 10, 20, 10, 0, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 10, 23, 59, 59, 0, time.Local), // 21 Hari
			ReceiptNumber: "STT-BPK-2026/10/042",
			Status:        "overdue",
			Notes:         "Perlu pengiriman teguran keterlambatan",
		},
		// 3. Sudah Dikembalikan (Row 3 HTML) - nazmi
		{
			BookingCode:   "BK-20261022-003",
			BookID:        bookHukumIndo.ID,
			BorrowerName:  "nazmi",
			BorrowerPhone: "457456456464",
			BorrowerEmail: "super@bpk.go.id",
			BorrowDate:    time.Date(2026, 10, 22, 9, 15, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 12, 23, 59, 59, 0, time.Local),
			ReturnDate:    &retNazmi,
			ReceiptNumber: "STT-BPK-2026/10/058",
			Status:        "returned",
			Notes:         "Buku dikembalikan dalam kondisi baik",
		},
		// 4. Sudah Dikembalikan (Row 4 HTML) - hahah
		{
			BookingCode:   "BK-20260910-004",
			BookID:        bookML.ID,
			BorrowerName:  "hahah",
			BorrowerPhone: "0808080808",
			BorrowerEmail: "haha@gmail.com",
			BorrowDate:    time.Date(2026, 9, 10, 14, 0, 0, 0, time.Local),
			DueDate:       time.Date(2026, 10, 1, 23, 59, 59, 0, time.Local),
			ReturnDate:    &retHaha,
			ReceiptNumber: "STT-BPK-2026/09/015",
			Status:        "returned",
		},
		// 5. Sudah Dikembalikan - Dr. Herman Santoso
		{
			BookingCode:   "BK-20261015-005",
			BookID:        bookPajak.ID,
			BorrowerName:  "Dr. Herman Santoso, M.Si",
			BorrowerPhone: "081366992211",
			BorrowerEmail: "herman.santoso@unila.ac.id",
			BorrowDate:    time.Date(2026, 10, 15, 11, 0, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 5, 23, 59, 59, 0, time.Local),
			ReturnDate:    &retHerman,
			ReceiptNumber: "STT-BPK-2026/10/033",
			Status:        "returned",
		},
		// 6. Sudah Dikembalikan - Budi Santoso
		{
			BookingCode:   "BK-20261012-006",
			BookID:        bookSAP.ID,
			BorrowerName:  "Budi Santoso, S.E.",
			BorrowerPhone: "081234567890",
			BorrowerEmail: "budi.santoso@bpk.go.id",
			BorrowDate:    time.Date(2026, 10, 12, 13, 45, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 2, 23, 59, 59, 0, time.Local),
			ReturnDate:    &retBudi,
			ReceiptNumber: "STT-BPK-2026/10/028",
			Status:        "returned",
		},
		// 7. Sedang Dipinjam - Ratna Dewi
		{
			BookingCode:   "BK-20261105-007",
			BookID:        bookSPIP.ID,
			BorrowerName:  "Dr. Ratna Dewi, S.E., M.Acc",
			BorrowerPhone: "081299887766",
			BorrowerEmail: "ratna.dewi@unila.ac.id",
			BorrowDate:    time.Date(2026, 11, 5, 10, 30, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 26, 23, 59, 59, 0, time.Local),
			ReceiptNumber: "STT-BPK-2026/11/014",
			Status:        "borrowed",
		},
		// 8. Overdue - Hendrawan Saputra
		{
			BookingCode:   "BK-20261018-008",
			BookID:        bookTipikor.ID,
			BorrowerName:  "Drs. Hendrawan Saputra, M.Si",
			BorrowerPhone: "085311223344",
			BorrowerEmail: "hendrawan@lamsel.go.id",
			BorrowDate:    time.Date(2026, 10, 18, 9, 0, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 8, 23, 59, 59, 0, time.Local),
			ReceiptNumber: "STT-BPK-2026/10/039",
			Status:        "overdue",
		},
		// 9. Sudah Dikembalikan - Wahyu Hidayat
		{
			BookingCode:   "BK-20261025-009",
			BookID:        bookInvestigasi.ID,
			BorrowerName:  "Wahyu Hidayat, M.M.",
			BorrowerPhone: "081244556677",
			BorrowerEmail: "wahyu.h@bpk.go.id",
			BorrowDate:    time.Date(2026, 10, 25, 8, 45, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 15, 23, 59, 59, 0, time.Local),
			ReturnDate:    &retWahyu,
			ReceiptNumber: "STT-BPK-2026/10/071",
			Status:        "returned",
		},
		// 10. Sedang Dipinjam - Arifin Prasetyo
		{
			BookingCode:   "BK-20261108-010",
			BookID:        bookCyber.ID,
			BorrowerName:  "Arifin Prasetyo, S.Kom.",
			BorrowerPhone: "081355667788",
			BorrowerEmail: "arifin.p@bpk.go.id",
			BorrowDate:    time.Date(2026, 11, 8, 15, 0, 0, 0, time.Local),
			DueDate:       time.Date(2026, 11, 29, 23, 59, 59, 0, time.Local),
			ReceiptNumber: "STT-BPK-2026/11/022",
			Status:        "borrowed",
		},
	}

	// Jangan buat variabel now tidak terpakai
	_ = now

	for _, b := range bookings {
		if err := db.Create(&b).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Transaksi sirkulasi peminjaman buku awal berhasil dibuat (kombinasi 21 hari, overdue, returned).", len(bookings))
	return nil
}

func seedVisitReservations(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.VisitReservation{}).Count(&count)
	if count > 0 {
		return nil
	}

	visits := []model.VisitReservation{
		{
			InstitutionName: "Inspektorat Kab. Lampung Selatan",
			PersonInCharge:  "Drs. Hendrawan Saputra, M.Si",
			Phone:           "085311223344",
			Email:           "inspektorat@lampungselatankab.go.id",
			TotalVisitor:    8,
			VisitDate:       time.Date(2026, 11, 24, 9, 0, 0, 0, time.Local),
			TimeSlot:        "09:00 WIB",
			RoomLocation:    "Ruang Rapat Lantai 2",
			Purpose:         "Studi Banding Tata Kelola",
			VisitLetterPath: "/storage/surat/Surat_Tugas_Inspektorat_Lamsel.pdf",
			Status:          "confirmed",
			Notes:           "Disetujui oleh Kepala Subbagian Humas",
		},
		{
			InstitutionName: "Fakultas Ekonomi & Bisnis Unila",
			PersonInCharge:  "Dr. Ratna Dewi, S.E., M.Acc",
			Phone:           "081299887766",
			Email:           "ratna.dewi@unila.ac.id",
			TotalVisitor:    15,
			VisitDate:       time.Date(2026, 11, 25, 13, 30, 0, 0, time.Local),
			TimeSlot:        "13:30 WIB",
			RoomLocation:    "Ruang Baca LION",
			Purpose:         "Riset Skripsi & LHP Terbuka",
			VisitLetterPath: "/storage/surat/Surat_Permohonan_FEB_Unila.pdf",
			Status:          "pending",
			Notes:           "Menunggu verifikasi admin atas surat permohonan",
		},
		{
			InstitutionName: "Bappeda Kota Bandar Lampung",
			PersonInCharge:  "Irfan Hakim, S.T., M.M.",
			Phone:           "081188223344",
			Email:           "bappeda@bandarlampungkota.go.id",
			TotalVisitor:    5,
			VisitDate:       time.Date(2026, 11, 27, 10, 0, 0, 0, time.Local),
			TimeSlot:        "10:00 WIB",
			RoomLocation:    "Auditorium Mini LION",
			Purpose:         "Literasi Akuntansi Publik",
			VisitLetterPath: "/storage/surat/Surat_Bappeda_KBL.pdf",
			Status:          "confirmed",
		},
	}

	for _, v := range visits {
		if err := db.Create(&v).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Jadwal reservasi kunjungan kedinasan awal berhasil dibuat.", len(visits))
	return nil
}

func seedAttendances(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.Attendance{}).Count(&count)
	if count > 0 {
		return nil
	}

	attendances := []model.Attendance{
		{
			VisitorName:        "Rian Pratama, S.E., Ak., CA",
			VisitorType:        "internal",
			NipNik:             "19920815 201801 1 002",
			Institution:        "Pemeriksa Madya â€¢ BPK Lampung",
			VerificationMethod: "face_recognition",
			GateLocation:       "Turnstile Gate #01",
			CheckinTime:        time.Date(2026, 11, 19, 8, 14, 0, 0, time.Local),
		},
		{
			VisitorName:        "Dr. Herman Santoso, M.Si",
			VisitorType:        "external",
			NipNik:             "NIDN. 0014087102",
			Institution:        "Dosen Peneliti â€¢ FEB Universitas Lampung",
			VerificationMethod: "qr_code",
			GateLocation:       "Kios Mandiri Lobby",
			CheckinTime:        time.Date(2026, 11, 19, 8, 35, 0, 0, time.Local),
		},
		{
			VisitorName:        "Siti Aminah, S.E.",
			VisitorType:        "internal",
			NipNik:             "19940315 201901 2 004",
			Institution:        "Subbagian Keuangan â€¢ BPK Lampung",
			VerificationMethod: "face_recognition",
			GateLocation:       "Turnstile Gate #01",
			CheckinTime:        time.Date(2026, 11, 19, 8, 48, 0, 0, time.Local),
		},
		{
			VisitorName:        "Deni Pratama",
			VisitorType:        "external",
			NipNik:             "1871021405980003",
			Institution:        "Mahasiswa Magister Akuntansi Unila",
			VerificationMethod: "manual",
			GateLocation:       "Resepsionis TU",
			CheckinTime:        time.Date(2026, 11, 19, 9, 12, 0, 0, time.Local),
		},
		{
			VisitorName:        "Bambang Soediro, S.H.",
			VisitorType:        "external",
			NipNik:             "19780512 200312 1 001",
			Institution:        "Biro Hukum Pemprov Lampung",
			VerificationMethod: "manual",
			GateLocation:       "Resepsionis TU",
			CheckinTime:        time.Date(2026, 11, 19, 9, 30, 0, 0, time.Local),
		},
	}

	for _, a := range attendances {
		if err := db.Create(&a).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Log presensi kehadiran awal berhasil dibuat.", len(attendances))
	return nil
}

func seedSurveys(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.Survey{}).Count(&count)
	if count > 0 {
		return nil
	}

	// 13 ratings:
	// Rating 1: 0 (0%)
	// Rating 2: 4 (31%)
	// Rating 3: 3 (23%)
	// Rating 4: 4 (31%)
	// Rating 5: 2 (15%)
	// Total = 43 -> Average = 3.3 / 5.0 (Sesuai 100% dengan tampilan HTML)
	surveys := []model.Survey{
		// Rating 2 (Buruk)
		{
			VisitorName:  "gfgsgs",
			VisitorType:  "internal",
			RatingEmoji:  2,
			FeedbackText: "Koleksi buku perpajakan edisi 2024 mohon diperbanyak",
			CreatedAt:    time.Date(2026, 10, 1, 15, 18, 0, 0, time.Local),
		},
		{
			VisitorName:  "jin",
			VisitorType:  "external",
			RatingEmoji:  2,
			FeedbackText: "tidak bagus",
			CreatedAt:    time.Date(2026, 9, 6, 5, 52, 0, 0, time.Local),
		},
		{
			VisitorName:  "Kurniawan",
			VisitorType:  "external",
			RatingEmoji:  2,
			FeedbackText: "Koneksi wifi di ruang baca utama sempat lambat saat unduh PDF",
			CreatedAt:    time.Date(2026, 9, 14, 11, 20, 0, 0, time.Local),
		},
		{
			VisitorName:  "Rahmat H.",
			VisitorType:  "internal",
			RatingEmoji:  2,
			FeedbackText: "AC di pojok rak referensi hukum kurang dingin",
			CreatedAt:    time.Date(2026, 9, 22, 14, 40, 0, 0, time.Local),
		},

		// Rating 3 (Cukup)
		{
			VisitorName:  "Suryadi",
			VisitorType:  "internal",
			RatingEmoji:  3,
			FeedbackText: "Cukup baik, tapi waktu peminjaman jika bisa diperpanjang online",
			CreatedAt:    time.Date(2026, 9, 18, 10, 10, 0, 0, time.Local),
		},
		{
			VisitorName:  "Mega Utami",
			VisitorType:  "external",
			RatingEmoji:  3,
			FeedbackText: "Pelayanan ramah, ruang baca tenang dan nyaman",
			CreatedAt:    time.Date(2026, 9, 25, 13, 0, 0, 0, time.Local),
		},
		{
			VisitorName:  "Fauzan",
			VisitorType:  "external",
			RatingEmoji:  3,
			FeedbackText: "Proses cari buku di katalog cukup mudah",
			CreatedAt:    time.Date(2026, 10, 5, 9, 30, 0, 0, time.Local),
		},

		// Rating 4 (Baik)
		{
			VisitorName:  "dudung",
			VisitorType:  "internal",
			RatingEmoji:  4,
			FeedbackText: "Katalog sangat lengkap dan sistem pencarian cepat",
			CreatedAt:    time.Date(2026, 9, 8, 3, 12, 0, 0, time.Local),
		},
		{
			VisitorName:  "Anisa Rahmawati, M.Si",
			VisitorType:  "external",
			RatingEmoji:  4,
			FeedbackText: "Sangat terbantu untuk riset skripsi dan LHP publik",
			CreatedAt:    time.Date(2026, 9, 28, 15, 45, 0, 0, time.Local),
		},
		{
			VisitorName:  "Drs. Hendrawan Saputra",
			VisitorType:  "external",
			RatingEmoji:  4,
			FeedbackText: "Fasilitas studi banding sangat representatif dan nyaman",
			CreatedAt:    time.Date(2026, 10, 10, 11, 15, 0, 0, time.Local),
		},
		{
			VisitorName:  "Pratama Wijaya",
			VisitorType:  "internal",
			RatingEmoji:  4,
			FeedbackText: "Proses booking buku sangat cepat tanpa antre",
			CreatedAt:    time.Date(2026, 10, 18, 16, 20, 0, 0, time.Local),
		},

		// Rating 5 (Sangat Baik)
		{
			VisitorName:  "Rian Pratama",
			VisitorType:  "internal",
			RatingEmoji:  5,
			FeedbackText: "Inovasi perpustakaan digital BPK Lampung luar biasa prima!",
			CreatedAt:    time.Date(2026, 10, 24, 14, 0, 0, 0, time.Local),
		},
		{
			VisitorName:  "Dr. Herman Santoso",
			VisitorType:  "external",
			RatingEmoji:  5,
			FeedbackText: "Pelayanan pustakawan sangat profesional dan literasi akuntansi publik terlengkap",
			CreatedAt:    time.Date(2026, 10, 29, 10, 50, 0, 0, time.Local),
		},
	}

	for _, s := range surveys {
		if err := db.Create(&s).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Penilaian survei 5 emoji berhasil dibuat (Rata-rata tepat 3.3/5.0).", len(surveys))
	return nil
}

func seedMonthlyArchives(db *gorm.DB) error {
	var count int64
	db.Unscoped().Model(&model.MonthlyArchive{}).Count(&count)
	if count > 0 {
		return nil
	}

	archives := []model.MonthlyArchive{
		{
			PeriodMonth:     "2026-10",
			PeriodLabel:     "Oktober 2026",
			TotalActivities: 9,
			Status:          "Tersimpan",
			FilePath:        "/storage/reports/Rekap_Arsip_Oktober_2026.csv",
			ArchivedAt:      time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local),
		},
		{
			PeriodMonth:     "2026-09",
			PeriodLabel:     "September 2026",
			TotalActivities: 139,
			Status:          "Tersimpan",
			FilePath:        "/storage/reports/Rekap_Arsip_September_2026.csv",
			ArchivedAt:      time.Date(2026, 10, 1, 0, 0, 0, 0, time.Local),
		},
		{
			PeriodMonth:     "2026-08",
			PeriodLabel:     "Agustus 2026",
			TotalActivities: 85,
			Status:          "Tersimpan",
			FilePath:        "/storage/reports/Rekap_Arsip_Agustus_2026.csv",
			ArchivedAt:      time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local),
		},
		{
			PeriodMonth:     "2026-07",
			PeriodLabel:     "Juli 2026",
			TotalActivities: 12,
			Status:          "Tersimpan",
			FilePath:        "/storage/reports/Rekap_Arsip_Juli_2026.csv",
			ArchivedAt:      time.Date(2026, 8, 1, 0, 0, 0, 0, time.Local),
		},
	}

	for _, a := range archives {
		if err := db.Create(&a).Error; err != nil {
			return err
		}
	}
	log.Printf("[Seeder] %d Riwayat arsip bulanan berhasil dibuat.", len(archives))
	return nil
}

