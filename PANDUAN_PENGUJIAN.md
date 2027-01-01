# Panduan Pengujian Ocula

Dokumen ini menjelaskan cara menguji Ocula melalui aplikasi Android dan API backend. Pengujian demo online merupakan jalur utama; menjalankan backend secara lokal bersifat opsional.

## 1. Pengujian Demo Online

Backend demo Ocula tersedia melalui Render.

| Komponen | Alamat |
|---|---|
| Base URL API | `https://ocula-backend-nwl4.onrender.com/api/v1` |
| Health check | [https://ocula-backend-nwl4.onrender.com/healthz](https://ocula-backend-nwl4.onrender.com/healthz) |
| Readiness check | [https://ocula-backend-nwl4.onrender.com/readyz](https://ocula-backend-nwl4.onrender.com/readyz) |
| Dokumentasi API | [Postman](https://documenter.getpostman.com/view/45183766/2sBYPzWr8X) |

`/healthz` memeriksa apakah proses API merespons. `/readyz` memeriksa kesiapan layanan, termasuk koneksi ke PostgreSQL.

### 1.1 Melalui aplikasi Android

1. Instal APK Ocula yang disediakan oleh tim atau melalui kanal distribusi resmi proyek.
2. Pastikan perangkat terhubung ke internet.
3. Masuk menggunakan akun pengujian yang diberikan oleh tim proyek.
4. Uji alur guru, seperti pengelolaan ruang belajar, materi, dan kuis.
5. Uji alur siswa, seperti bergabung ke ruang belajar, mengakses materi, mengirim progres, dan mengerjakan kuis.
6. Uji eye tracking, kalibrasi, dan interaksi gaze pada perangkat Android yang kompatibel serta dengan lisensi SDK yang masih berlaku.

APK demo dikonfigurasi untuk menggunakan backend Render. Karena itu, pengujian aplikasi secara online tidak memerlukan backend lokal.

### 1.2 Melalui Postman

Gunakan [Postman API Documentation](https://documenter.getpostman.com/view/45183766/2sBYPzWr8X) untuk melihat endpoint, parameter, body request, dan contoh response.

Dokumentasi Postman proyek saat ini menggunakan alamat Render. Untuk pengujian online, request dapat dijalankan langsung menggunakan konfigurasi tersebut. Base URL layanan adalah:

```text
https://ocula-backend-nwl4.onrender.com/api/v1
```

Urutan pengujian API yang disarankan:

1. Periksa endpoint health dan readiness.
2. Registrasikan atau login akun guru menggunakan endpoint autentikasi.
3. Gunakan `access_token` dari response autentikasi pada request yang memerlukan autentikasi.
4. Buat ruang belajar dan kode undangan sebagai guru.
5. Registrasikan atau login akun siswa, lalu gunakan kode undangan untuk bergabung.
6. Buat mata pelajaran, topik, materi, dan kuis sebagai guru.
7. Publikasikan materi dan kuis, lalu akses dan kerjakan sebagai siswa.
8. Periksa progres belajar dan hasil pengerjaan kuis melalui endpoint terkait.

Untuk endpoint terproteksi, kirim access token melalui header berikut:

```http
Authorization: Bearer <access_token>
```

Endpoint login, registrasi, refresh token, dan health/readiness tidak memerlukan access token. Endpoint pengelolaan data guru dan siswa memerlukan autentikasi serta role yang sesuai.

**Penggunaan data demo:** gunakan akun dan data khusus pengujian yang diberikan oleh tim. Hindari memasukkan data pribadi atau menggunakan ulang kata sandi dari layanan lain. Data pada server demo merupakan data pengujian dan dapat berubah selama pengelolaan proyek.

## 2. Pengujian Lokal

Pengujian lokal ditujukan bagi penguji yang ingin menjalankan API dan database pada komputer sendiri. Langkah ini tidak diperlukan untuk mencoba demo online.

### 2.1 Persyaratan

- Git.
- Docker Engine dengan Docker Compose.
- Koneksi internet untuk mengunduh dependency dan image yang diperlukan.

### 2.2 Mengambil source code

```bash
git clone https://github.com/kai-zenn/Ocula-Backend.git
cd Ocula-Backend
git switch --track origin/deploy/demo-backend
```

Branch `deploy/demo-backend` digunakan karena memuat konfigurasi backend demo yang didokumentasikan di sini.

### 2.3 Menyiapkan konfigurasi

Buat file `.env` dari template:

```bash
cp .env.example .env
```

Sebelum menjalankan container, ubah setidaknya nilai berikut pada `.env`:

- `POSTGRES_PASSWORD`: kata sandi database lokal.
- `JWT_SECRET`: secret acak minimal 32 byte.
- `MATERIAL_STORAGE_DRIVER=local`: menggunakan volume filesystem lokal pada Docker Compose.

Jangan menggunakan kredensial production atau memasukkan file `.env` ke Git.

### 2.4 Menjalankan backend

```bash
docker compose up --build -d
```

Docker Compose menjalankan PostgreSQL dan API. Saat container API dimulai, Dockerfile menjalankan migration database sebelum memulai HTTP server.

Lihat log API:

```bash
docker compose logs -f api
```

Periksa service lokal:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

Base URL untuk request API lokal:

```text
http://localhost:8080/api/v1
```

Jika menggunakan dokumentasi Postman yang dipublikasikan, ubah alamat request dari URL Render ke base URL lokal sebelum menjalankan pengujian lokal. Pengujian online tetap menggunakan URL Render.

### 2.5 Akun seed lokal (opsional)

Seed hanya dapat dijalankan ketika `APP_ENV` bukan `production`. Atur `SEED_TEACHER_PASSWORD` dan `SEED_STUDENT_PIN` pada `.env`, kemudian jalankan:

```bash
docker compose exec api /app/server seed
```

Seed menyediakan akun berikut apabila belum ada:

| Peran | Identitas |
|---|---|
| Guru | `teacher@example.test` |
| Siswa | `STU-0001` |
| Siswa | `STU-0002` |

Password guru dan PIN siswa mengikuti nilai `SEED_TEACHER_PASSWORD` dan `SEED_STUDENT_PIN` pada `.env`. Seed tidak membuat ruang belajar, mata pelajaran, topik, materi, atau kuis. Data pembelajaran tersebut perlu dibuat melalui aplikasi atau API.

### 2.6 Menghentikan service

```bash
docker compose down
```

Perintah tersebut menghentikan container tanpa menghapus volume database dan file. Hindari `docker compose down -v` kecuali memang ingin menghapus seluruh data lokal.

## 3. Batas Pengujian

- Eye tracking, kalibrasi, dan interaksi gaze diuji melalui aplikasi Android, bukan melalui Postman.
- Konversi DOCX/PPTX menjadi PDF memerlukan layanan Gotenberg yang dikonfigurasi. Konfigurasi Docker Compose lokal tidak otomatis menyediakan layanan tersebut.
- Pengujian lokal dengan storage `local` tidak menggunakan Neon Object Storage.
- Seed hanya menyediakan akun awal; data ruang belajar dan konten harus dibuat terpisah.
