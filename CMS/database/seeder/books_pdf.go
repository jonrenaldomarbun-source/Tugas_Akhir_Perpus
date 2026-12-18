package seeder

import (
	"CMS/internal/model"
	"gorm.io/gorm"
)

// BuildDefaultBooks mengembalikan 30 buku resmi dari Daftar Koleksi Buku BPK Perwakilan Provinsi Lampung.
func BuildDefaultBooks(db *gorm.DB) []model.Book {
	var catKeu, catHkm, catTI, catMnj model.Category
	db.Where("code = ?", "KEU").First(&catKeu)
	db.Where("code = ?", "HKM").First(&catHkm)
	db.Where("code = ?", "TI").First(&catTI)
	db.Where("code = ?", "MNJ").First(&catMnj)

	return []model.Book{
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0001", Title: "Akuntansi sektor publik", Author: "Nordiawan, Deddi", DdcCode: "657.6 NOR a", Publisher: "Salemba Empat", PublishYear: "2006", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A1"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0003", Title: "Kiat Menyikapi Pemeriksaan", Author: "Sumardjo", DdcCode: "657.45 SUM k 1", Publisher: "Bp Panca Usaha", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A1"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0005", Title: "Audit sektor publik Edisi 2", Author: "Indra, Bastian", DdcCode: "657.45 BAS a 1", Publisher: "Salemba Empat", PublishYear: "2007", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A1"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0008", Title: "Akuntansi Pajak", Author: "Waluyo", DdcCode: "657.46 WAL a", Publisher: "Salemba Empat", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A1"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0010", Title: "Auditing dan undang-undang sarbanes-oxley", Author: "Tunggal, Iman Sjahputra", DdcCode: "657.24 TUN a", Publisher: "Harvarindo", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A1"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0013", Title: "Soal Jawab Perpajakan", Author: "Manullang", DdcCode: "336.2 MAN s.1", Publisher: "Srikandi", PublishYear: "2005", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A2"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0016", Title: "Pelaporan pajak penghasilan edisi revisi", Author: "Gustian Djuanda", DdcCode: "336,24 DJU p 1", Publisher: "Gramedia Pustaka Utama", PublishYear: "2004", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A2"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0018", Title: "Analisis Kredit untuk Account Officer", Author: "Jopie Jusuf", DdcCode: "332.7 JUS a", Publisher: "Gramedia Pustaka Utama", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A2"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0021", Title: "Ekonomi publik : untuk keuangan & pembangunan daerah", Author: "Suparmoko", DdcCode: "657.661 SUP e", Publisher: "Andi", PublishYear: "2002", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A2"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0024", Title: "Kamus istilah akuntansi : Inggris Indonesia Indonesia Inggris", Author: "Aliminsyah dan Padji", DdcCode: "657 ALI k1", Publisher: "Yrama Widya", PublishYear: "2002", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A2"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0033", Title: "Pengantar Ilmu Hukum", Author: "Titik Triwulan Tutik", DdcCode: "340 TUT p", Publisher: "Prestasi Pustaka", PublishYear: "2006", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B1"},
		{CategoryID: catMnj.ID, CollectionType: "buku_tercetak", BmnCode: "0038", Title: "Menghitung konstruksi beton", Author: "Adiyono", DdcCode: "690 ADI m", Publisher: "Griya Kreasi", PublishYear: "2006", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak D1"},
		{CategoryID: catMnj.ID, CollectionType: "buku_tercetak", BmnCode: "0041", Title: "Menghitung biaya membuat rumah", Author: "Renggo S.W.", DdcCode: "692.5 REN m", Publisher: "Griya Kreasi", PublishYear: "2009", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak D1"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0044", Title: "Advanced financial accounting = akuntansi keuangan lanjutan - Buku 1", Author: "Baker, Richard E.", DdcCode: "657 BAK a.1", Publisher: "Salemba Empat", PublishYear: "2005", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A3"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0045", Title: "Advanced financial accounting = akuntansi keuangan lanjutan - Buku 2", Author: "Baker, Richard E.", DdcCode: "657 BAK a.2", Publisher: "Salemba Empat", PublishYear: "2006", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A3"},
		{CategoryID: catTI.ID, CollectionType: "buku_tercetak", BmnCode: "0047", Title: "Kamus Teknik Inggris - Indonesia", Author: "Sarjoni Basri", DdcCode: "620.003 BAS k", Publisher: "Rineka Cipta", PublishYear: "1995", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak C1"},
		{CategoryID: catTI.ID, CollectionType: "buku_tercetak", BmnCode: "0049", Title: "Sekuriti dan Administrasi Windows Vista", Author: "Rafiudin, Rahmat", DdcCode: "005.43769 raf s", Publisher: "PT. ELEX MEDIA KOMPUTINDO", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak C1"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0051", Title: "Himpunan undang-undang perbankan republik indonesia", Author: "Afnil Guza", DdcCode: "332 HIM", Publisher: "Asa Mandiri", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B1"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0053", Title: "Hukum Lingkungan Masalah & Penanggulangannya", Author: "P. Joko Subagyo", DdcCode: "344.04 SUB h", Publisher: "Rineka Cipta", PublishYear: "2005", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B1"},
		{CategoryID: catMnj.ID, CollectionType: "buku_tercetak", BmnCode: "0055", Title: "Administrasi Publik", Author: "Santoso, Pandji", DdcCode: "351 SAN a", Publisher: "Refika Aditama", PublishYear: "2008", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak D1"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0057", Title: "Himpunan peraturan perundang-undangan jaminan fidusia dan hak tanggungan", Author: "Tim Redaksi", DdcCode: "348 HIM", Publisher: "Indonesia Legal Center Publishing", PublishYear: "2010", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B1"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0061", Title: "Teori Umum tentang Hukum dan Negara", Author: "Hans Kelsen", DdcCode: "340.1 Kel T1 KEL t", Publisher: "Nusamedia", PublishYear: "2006", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B2"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0062", Title: "Hukum Acara Perdata Tentang Gugatan, Persidangan, Penyitaan, Pembuktian dan Putusan Pengadilan", Author: "M. Yahya Harahap", DdcCode: "347.07 HAR h", Publisher: "Sinar Grafika", PublishYear: "2005", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B2"},
		{CategoryID: catKeu.ID, CollectionType: "buku_tercetak", BmnCode: "0064", Title: "Forex trading", Author: "Susanto Ivan", DdcCode: "332.6 SUS f", Publisher: "Andi", PublishYear: "2007", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak A3"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0067", Title: "Undang-Undang Yayasan", Author: "Bhuana Ilmu Populer", DdcCode: "348.02 UND", Publisher: "Bhuana Ilmu Komputer", PublishYear: "2007", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B2"},
		{CategoryID: catHkm.ID, CollectionType: "buku_tercetak", BmnCode: "0069", Title: "Hukum acara pidana indonesia", Author: "Andi, Hamzah", DdcCode: "340.05 HAM h 1", Publisher: "Sinar Grafika", PublishYear: "2012", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak B2"},
		{CategoryID: catMnj.ID, CollectionType: "buku_tercetak", BmnCode: "0071", Title: "English grammar in use", Author: "Murphy, Raymond", DdcCode: "425 MUR e", Publisher: "Cambridge University Press", PublishYear: "1998", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak D2"},
		{CategoryID: catTI.ID, CollectionType: "buku_tercetak", BmnCode: "0073", Title: "Aplikasi Statistika dalam penelitian", Author: "Ating, Somantri", DdcCode: "310 SOM a 1", Publisher: "Pustaka Setia", PublishYear: "2006", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak C1"},
		{CategoryID: catTI.ID, CollectionType: "buku_tercetak", BmnCode: "0076", Title: "Panduan lengkap microsoft access 2007", Author: "Madcom", DdcCode: "005.3 p", Publisher: "Madcom", PublishYear: "2007", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak C1"},
		{CategoryID: catMnj.ID, CollectionType: "buku_tercetak", BmnCode: "0077", Title: "Analisis SWOT : teknik membedah kasus bisnis - reorientasi konsep perencanaan strategis untuk menghadapi abad 21", Author: "Rangkuti, Freddy", DdcCode: "658.401 RAN a", Publisher: "Gramedia Pustaka Utama", PublishYear: "2005", StockTotal: 3, StockAvailable: 3, ShelfLocation: "Rak D2"},
	}
}

