<p align="center">
  <img src="CMS/web/static/images/lion.png" alt="Logo LION" width="180">
</p>

<h1 align="center">Portal LION</h1>

<p align="center">
  <b>Library On haNd</b>: Sistem Informasi Kepustakaan Digital<br>
  Perpustakaan BPK RI Perwakilan Provinsi Lampung
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Python-3.11+-3776AB?logo=python&logoColor=white" alt="Python">
  <img src="https://img.shields.io/badge/Flutter-App-02569B?logo=flutter&logoColor=white" alt="Flutter">
  <img src="https://img.shields.io/badge/PostgreSQL-Database-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL">
</p>

<p align="center">
  <a href="https://lion-perpus-bpk.vercel.app"><b>🌐 Website Admin</b></a> ·
  <a href="../../releases/latest/download/app-release.apk"><b>📱 Download APK</b></a> ·
  <a href="#-menjalankan-di-lokal">Cara Menjalankan</a>
</p>

---

Portal LION adalah sistem kepustakaan digital untuk Perpustakaan BPK RI Perwakilan Provinsi Lampung, terdiri dari website admin untuk mengelola perpustakaan dan aplikasi Flutter untuk pengguna.

## 🌍 Status

| Bagian | Keterangan |
| --- | --- |
| **Website admin** | Sudah di-hosting di Vercel: https://lion-perpus-bpk.vercel.app |
| **Aplikasi HP** | Dibuat dengan Flutter, APK Android diunduh lewat [Releases](../../releases/latest) dan terhubung ke server Vercel |

## ✨ Fitur Utama

- 🖥️ **Website admin** untuk mengelola perpustakaan.
- 📱 **Aplikasi pengguna** berbasis Flutter.
- 🙂 **Pengenalan wajah** dengan InsightFace.

## 🧩 Arsitektur

```mermaid
flowchart LR
    A[📱 Aplikasi Flutter] --> C[⚙️ Backend Go]
    B[🖥️ Admin CMS Web] --> C
    C --> D[(PostgreSQL)]
    C --> E[🙂 Face Service]
```

| Folder | Isi |
| --- | --- |
| `cms/` | Backend API Go (Gin + GORM) dan Admin CMS Web |
| `cms/face_service/` | Pengenalan wajah (Python FastAPI + InsightFace) |
| `user/` | Aplikasi pengguna (Flutter) |

## ☁️ Hosting dan Build APK

Bagian ini untuk **memperbarui versi online** setelah kode diubah. Kalau hanya ingin mencoba di komputer sendiri, lanjut ke [Menjalankan di Lokal](#-menjalankan-di-lokal).

<details open>
<summary><b>Update website yang di-hosting di Vercel</b></summary>

Jalankan di folder `cms/`:

```powershell
vercel deploy --prod -y --scope lion-perpus
```

</details>

<details open>
<summary><b>Build APK Android untuk HP</b></summary>

Jalankan di folder `user/`:

```powershell
flutter build apk --release --dart-define=API_BASE_URL=https://lion-perpus-bpk.vercel.app/api/v1
```

Hasil: `user/build/app/outputs/flutter-apk/app-release.apk`

</details>

## 🚀 Menjalankan di Lokal

**Prasyarat:** Go 1.22+, Python 3.11+, Flutter SDK, dan PostgreSQL (misalnya dari Laragon).

Setiap blok perintah di bawah dijalankan dari folder utama proyek.

### 1. Setup Face Service (cukup sekali)

```powershell
cd cms/face_service
python -m venv .venv
.venv\Scripts\activate
pip install -r requirements.txt
```

### 2. Jalankan Backend CMS

```powershell
cd cms
copy ".env example" .env
go run ./cmd/server
```

> Server otomatis menyalakan `face_service` jika `.venv` sudah terpasang.

### 3. Jalankan Aplikasi Flutter

```powershell
cd user
flutter pub get
flutter run
```

---

<p align="center">Perpustakaan BPK RI Perwakilan Provinsi Lampung</p>

## Akun Pengujian Default

- **Admin CMS:** `admin@bpk.go.id` / `admin123`
