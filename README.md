# Portal LION Perpustakaan BPK RI Perwakilan Provinsi Lampung

Sistem Perpustakaan Digital **LION (Library On haNd)** terdiri dari backend Go (`cms/`), layanan pengenalan wajah Python (`cms/face_service/`), dan aplikasi multi-platform Flutter (`user/`).

---

## Prasyarat Software
Pastikan software berikut sudah terpasang di perangkat:
- **Go** (1.22+)
- **Python** (3.11+)
- **Flutter SDK**
- **PostgreSQL** *(opsional untuk lokal — jika `DB_DRIVER=auto`, otomatis memakai SQLite `lion_perpus.db`)*

---

## Cara Instalasi & Menjalankan Proyek

### 1. Backend CMS & API (`cms/`)
*(Tidak perlu instalasi library tambahan, cukup Go)*
1. Salin file konfigurasi contoh dan sesuaikan nilainya:
   ```bash
   cd cms
   cp ".env example" .env
   ```
2. Jalankan server *(otomatis ikut menyalakan `face_service` jika `.venv` sudah terpasang)*:
   ```bash
   go run ./cmd/server
   ```
3. Jalankan unit test *(opsional)*:
   ```bash
   go test ./...
   ```

### 2. Service Pengenalan Wajah (`cms/face_service/`)
1. Cukup install dependensi Python **sekali saja**:
   ```bash
   cd cms/face_service
   python -m venv .venv
   .venv\Scripts\activate
   pip install -r requirements.txt
   ```
2. Jika ingin menyalakan manual terpisah *(opsional, karena sudah auto-start dari `cms`)*:
   ```bash
   uvicorn app:app --host 0.0.0.0 --port 8001
   ```

### 3. Aplikasi User Flutter (`user/`)
```bash
cd user
flutter pub get
flutter run
```
> **Catatan:** Untuk mode Web di server production, wajib menggunakan **HTTPS** agar browser mengizinkan akses kamera.

---

## Arsitektur & Alur Kerja Sistem Autentikasi

Sistem autentikasi mendukung 2 jenis pengguna dengan pemisahan peran dan aturan keamanan:

### 1. Pengguna Internal (Pegawai BPK)
- **Registrasi (`POST /api/v1/internal/register`)**:
  1. Memvalidasi format email dan memastikan domain sesuai `INTERNAL_EMAIL_DOMAIN` di `.env` (default: `@bpk.go.id`).
  2. Memvalidasi kekuatan password (minimal 8 karakter, mengandung huruf besar, huruf kecil, dan angka).
  3. Meng-hash password dengan `bcrypt` (cost 12) dan menyimpan user dengan `user_type = "internal"`, `is_email_verified = false`.
  4. Membuat token verifikasi acak (disimpan sebagai hash SHA-256 di `email_verification_tokens`) dan mengirim tautan verifikasi ke email dinas.
- **Verifikasi Email (`GET /api/v1/internal/verify-email?token=...`)**:
  - Memvalidasi hash token dan masa berlaku (`EMAIL_VERIFICATION_TTL_MINUTES`), menandai `used_at`, dan mengaktifkan `is_email_verified = true`.
- **Login (`POST /api/v1/internal/login`)**:
  - Hanya menerima email domain internal + password. Tidak diizinkan login melalui Google/Facebook.
  - Menggunakan pesan error generik (`"Email atau password salah"`) untuk mencegah enumerasi akun.
  - Menolak login (`403`) jika email belum diverifikasi atau akun nonaktif.
  - Menerbitkan JWT `access_token` (umur pendek) + `refresh_token` (disimpan sebagai hash SHA-256 di `refresh_tokens`).

### 2. Pengguna Eksternal (Publik)
- **Registrasi & Login Email (`POST /api/v1/external/register`, `POST /api/v1/external/login`, `GET /api/v1/external/verify-email`)**:
  - Menerima domain email bebas dengan field `full_name`, `email`, `phone` (opsional), `password`, `confirm_password`.
  - Alur verifikasi email dan penerbitan JWT sama seperti pengguna internal.
- **OAuth 2.0 Google & Facebook**:
  - `GET /api/v1/external/auth/google` & `GET /api/v1/external/auth/facebook`:
    - Membuat parameter `state` acak kriptografis (disimpan di memory store one-time use berumur 10 menit) untuk mencegah CSRF, lalu mengarahkan pengguna ke halaman login provider.
  - `GET /api/v1/external/auth/google/callback` & `GET /api/v1/external/auth/facebook/callback`:
    - Memvalidasi `state`, menukar `code` menjadi OAuth token, lalu mengambil `id`, `name`, dan `email` pengguna.
    - Jika `provider + provider_user_id` belum tertaut dan email belum ada, sistem otomatis membuat akun `external` baru (`is_email_verified = true`).
    - Jika email sudah terdaftar sebagai akun `external`, sistem menautkan akun ke provider tersebut di tabel `oauth_accounts`.
    - Jika email terdaftar sebagai akun `internal` BPK, login OAuth ditolak (`403 Forbidden`).

### 3. Manajemen Token & Reset Password (Umum)
- **Refresh Token (`POST /api/v1/auth/refresh`)**: Memvalidasi JWT refresh token + hash di database, mencabut token lama (*token rotation*), lalu menerbitkan pasangan token baru.
- **Logout (`POST /api/v1/auth/user-logout`)**: Mencabut refresh token di database (`revoked_at`).
- **Lupa & Reset Password (`POST /api/v1/auth/forgot-password`, `POST /api/v1/auth/reset-password`)**: Mengirim token reset berumur terbatas; saat password berhasil diubah, seluruh refresh token aktif pengguna otomatis dicabut.
- **Profil Aktif (`GET /api/v1/me`)**: Dilindungi `UserAuthMiddleware` (Bearer JWT Access Token).

---

## Panduan Setup OAuth (Google Cloud Console & Facebook Developers)

### A. Google Cloud Console
1. Buka [Google Cloud Console](https://console.cloud.google.com/) dan pilih atau buat project baru.
2. Masuk ke menu **APIs & Services -> OAuth consent screen**:
   - Pilih **External**, isi *App name* (misal `Perpustakaan LION BPK`), *User support email*, dan *Developer contact email*.
   - Tambahkan scope `userinfo.email` dan `userinfo.profile`.
3. Masuk ke menu **APIs & Services -> Credentials -> Create Credentials -> OAuth client ID**:
   - Pilih **Application type: Web application**.
   - Pada **Authorized redirect URIs**, tambahkan:
     ```
     http://localhost:8080/api/v1/external/auth/google/callback
     ```
     *(Untuk production, tambahkan URL domain HTTPS Anda.)*
4. Salin **Client ID** dan **Client Secret** ke file `cms/.env`:
   ```env
   GOOGLE_CLIENT_ID=...
   GOOGLE_CLIENT_SECRET=...
   GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/external/auth/google/callback
   ```


## Contoh Request cURL

### 1. Register Internal (BPK)
```bash
curl -X POST http://localhost:8080/api/v1/internal/register \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Budi Santoso",
    "email": "budi.santoso@bpk.go.id",
    "nip": "199001012020011001",
    "unit_kerja": "Subbagian Umum dan TI",
    "password": "PasswordKuat1",
    "confirm_password": "PasswordKuat1"
  }'
```

### 2. Verifikasi Email Internal
```bash
curl -X GET "http://localhost:8080/api/v1/internal/verify-email?token=<TOKEN_DARI_EMAIL_ATAU_LOG>"
```

### 3. Login Internal
```bash
curl -X POST http://localhost:8080/api/v1/internal/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "budi.santoso@bpk.go.id",
    "password": "PasswordKuat1"
  }'
```

### 4. Register Eksternal (Publik)
```bash
curl -X POST http://localhost:8080/api/v1/external/register \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Siti Aminah",
    "email": "siti.aminah@gmail.com",
    "phone": "081234567890",
    "password": "PasswordKuat1",
    "confirm_password": "PasswordKuat1"
  }'
```

### 5. Verifikasi Email Eksternal & Login Eksternal
```bash
curl -X GET "http://localhost:8080/api/v1/external/verify-email?token=<TOKEN_DARI_EMAIL_ATAU_LOG>"

curl -X POST http://localhost:8080/api/v1/external/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "siti.aminah@gmail.com",
    "password": "PasswordKuat1"
  }'
```

### 6. Login OAuth Google & Facebook
Buka URL berikut di browser/WebView (akan redirect ke halaman login provider lalu kembali ke callback):
- Google: `http://localhost:8080/api/v1/external/auth/google`
- Facebook: `http://localhost:8080/api/v1/external/auth/facebook`

### 7. Cek Profil Terproteksi (`/api/v1/me`)
```bash
curl -X GET http://localhost:8080/api/v1/me \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

### 8. Refresh Token & Logout
```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{ "refresh_token": "<REFRESH_TOKEN>" }'

curl -X POST http://localhost:8080/api/v1/auth/user-logout \
  -H "Content-Type: application/json" \
  -d '{ "refresh_token": "<REFRESH_TOKEN>" }'
```

### 9. Forgot & Reset Password
```bash
curl -X POST http://localhost:8080/api/v1/auth/forgot-password \
  -H "Content-Type: application/json" \
  -d '{ "email": "budi.santoso@bpk.go.id" }'

curl -X POST http://localhost:8080/api/v1/auth/reset-password \
  -H "Content-Type: application/json" \
  -d '{
    "token": "<RESET_TOKEN>",
    "password": "PasswordBaru2",
    "confirm_password": "PasswordBaru2"
  }'
```

----------------------------------------------------------------
Eksternal:
publik.demo@gmail.com
DemoUser123

Internal:
pegawai.demo@bpk.go.id
DemoUser123