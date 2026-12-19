# Portal LION — Perpustakaan BPK RI Perwakilan Provinsi Lampung

Sistem Informasi Kepustakaan Digital **LION (Library On haNd)** terdiri dari:
- **`cms/`** — Backend Go (Gin + GORM) & Admin CMS Web
- **`cms/face_service/`** — Layanan Pengenalan Wajah (Python FastAPI + InsightFace)
- **`user/`** — Aplikasi User Multi-Platform (Flutter)

---

## Prasyarat
- **Go** 1.22+
- **Python** 3.11+
- **Flutter SDK**
- **PostgreSQL** (misal dari Laragon untuk pengembangan lokal)

---

## Menjalankan di Lokal (Localhost)

### 1. Backend CMS & API (`cms/`)
```powershell
cd cms
copy ".env example" .env
go run ./cmd/server
```
> Server otomatis menyalakan `face_service` jika `.venv` di `cms/face_service/` sudah terpasang.

### 2. Setup `face_service` *(cukup sekali)*
```powershell
cd cms/face_service
python -m venv .venv
.venv\Scripts\activate
pip install -r requirements.txt
```

### 3. Aplikasi Flutter (`user/`)
```powershell
cd user
flutter pub get
flutter run
```

---

## Update Hosting & Build APK

### Update CMS ke Vercel
Jalankan di folder `cms/`:
```powershell
vercel deploy --prod -y --scope lion-perpus
```
- **URL Production:** https://lion-perpus-bpk.vercel.app

### Build APK Android (Terhubung ke Server Vercel)
Jalankan di folder `user/`:
```powershell
flutter build apk --release --dart-define=API_BASE_URL=https://lion-perpus-bpk.vercel.app/api/v1
```
- **Hasil APK:** `user/build/app/outputs/flutter-apk/app-release.apk`

---

## Akun Pengujian Default
- **Admin CMS:** `admin@bpk.go.id` / `admin123`
- **Internal BPK:** `pegawai.demo@bpk.go.id` / `DemoUser123`
- **Eksternal Publik:** `publik.demo@gmail.com` / `DemoUser123`
