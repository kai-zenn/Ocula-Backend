# Dokumentasi Teknis Ocula Backend

Dokumen ini menjelaskan rancangan dan implementasi backend Ocula pada branch `deploy/demo-backend`. Fokus pembahasan adalah komponen backend, alur request, pengelolaan data, autentikasi, dan integrasi layanan eksternal.

## 1. Ruang Lingkup

Ocula Backend menyediakan REST API yang digunakan aplikasi Android untuk autentikasi dan pengelolaan aktivitas pembelajaran. Fitur eye tracking, pengambilan koordinat tatapan, kalibrasi mata, dan dwell interaction merupakan tanggung jawab aplikasi Android; backend tidak memproses data gaze.

Fungsi utama backend meliputi:

- autentikasi akun guru dan siswa;
- pengelolaan ruang belajar dan enrollment;
- pengelolaan mata pelajaran, topik, dan materi;
- pencatatan progres materi;
- pengelolaan kuis dan pengerjaan siswa;
- penyimpanan serta distribusi lampiran materi.

## 2. Arsitektur Aplikasi

```mermaid
flowchart LR
    A[Ocula Android] -->|HTTPS / REST API| B[Go + Gin API]
    B --> C[Router dan Middleware]
    C --> D[HTTP Handler dan DTO]
    D --> E[Use Case]
    E --> F[Repository]
    F --> G[(PostgreSQL)]
    E --> H[File Storage Adapter]
    H --> I[(S3-compatible Object Storage)]
    E --> J[Document Converter Client]
    J --> K[Gotenberg]
```

Alur request dimulai dari router Gin dan middleware, kemudian diteruskan ke handler HTTP. Handler memvalidasi request dan memanggil use case. Aturan bisnis berada pada use case; akses database dilakukan melalui repository, sedangkan operasi file menggunakan interface storage. Integrasi konversi dokumen dilakukan melalui client Gotenberg.

## 3. Struktur Komponen

| Direktori | Tanggung jawab |
|---|---|
| `cmd/api` | Entry point, dependency wiring, HTTP server, migration, dan seed command |
| `internal/config` | Membaca serta memvalidasi environment variables |
| `internal/delivery/http` | Router, handler, dan middleware HTTP |
| `internal/dto` | Struktur request dan response API |
| `internal/entity` | Model domain dan entitas data |
| `internal/usecase` | Aturan bisnis autentikasi dan pembelajaran |
| `internal/repository` | Kontrak akses data dan implementasi PostgreSQL |
| `internal/pkgs` | Database, token, hashing, rate limiter, storage, converter, dan utilitas |
| `migrations` | Perubahan skema database dalam file SQL berversi |
| `internal/seed` | Pembuatan akun awal untuk lingkungan non-production |

## 4. Autentikasi dan Otorisasi

Guru melakukan autentikasi menggunakan email dan password, sedangkan siswa menggunakan student code dan PIN. Password dan PIN disimpan dalam bentuk hash menggunakan Argon2id.

Setelah autentikasi berhasil, backend menerbitkan access token JWT dan refresh token. Access token dikirim pada request terproteksi menggunakan header:

```http
Authorization: Bearer <access_token>
```

Refresh token disimpan di database dalam bentuk hash SHA-256. Ketika token digunakan untuk refresh, backend melakukan rotasi token. Session dihubungkan dengan akun dan statusnya diperiksa ketika access token digunakan.

Route `/api/v1/teacher/*` menerapkan autentikasi dan pembatasan role guru. Route `/api/v1/student/*` menerapkan autentikasi dan pembatasan role siswa. Use case juga melakukan pemeriksaan kepemilikan resource atau enrollment pada operasi yang relevan.

Endpoint health, login, registrasi, dan refresh tersedia tanpa access token. Registrasi guru dan siswa pada implementasi ini bersifat publik dan dilengkapi pembatasan request per IP. Pembatasan tersebut berjalan di memori proses, bukan sebagai sistem rate limiting terdistribusi.

## 5. Alur Fitur Pembelajaran

### 5.1 Ruang belajar dan enrollment

Guru membuat learning space dan kode undangan. Siswa menggunakan kode undangan untuk bergabung. Backend mencatat enrollment yang menghubungkan akun siswa dengan ruang belajar.

### 5.2 Materi dan progres

Guru menyusun materi melalui struktur mata pelajaran (`subject`), topik (`topic`), dan materi (`material`). Materi dibuat sebagai draft dan dapat dipublikasikan. Siswa dengan enrollment aktif dapat mengakses materi yang telah dipublikasikan serta mengirim progres pembelajaran.

### 5.3 Kuis dan pengerjaan

Guru membuat kuis, versi kuis, pertanyaan, serta pilihan jawaban. Versi kuis dipublikasikan sebelum dapat dikerjakan siswa. Siswa mengirim jawaban melalui quiz attempt. Backend memvalidasi hubungan pertanyaan dan pilihan jawaban, menghitung nilai berdasarkan konfigurasi soal, serta menyimpan hasil pengerjaan.

Jenis soal yang diimplementasikan pada branch ini adalah `MULTIPLE_CHOICE`.

## 6. Database dan Migration

Backend menggunakan PostgreSQL. Perubahan skema dikelola melalui file SQL berversi dan dijalankan menggunakan `golang-migrate`.

| Migration | Cakupan utama |
|---|---|
| `000001_accounts_learning` | Akun, ruang belajar, kode undangan, enrollment, dan consent |
| `000002_learning_content` | Mata pelajaran, topik, materi, kuis, versi, pertanyaan, dan opsi |
| `000003_learning_progress` | Progres materi, quiz attempt, dan jawaban attempt |
| `000004_accessibility_devices` | Pengaturan aksesibilitas, perangkat, sesi kalibrasi, dan sesi autentikasi |
| `000005_material_attachments` | Metadata lampiran materi |

Data relasional dan metadata lampiran disimpan pada PostgreSQL. Isi file lampiran disimpan terpisah melalui storage adapter.

## 7. Penyimpanan dan Konversi Dokumen

Backend mendukung lampiran PDF, DOCX, dan PPTX. Interface `IFileStorage` menyediakan abstraksi penyimpanan agar aplikasi dapat menggunakan local filesystem atau storage yang kompatibel dengan S3.

Pada deployment demo, file disimpan melalui Neon Object Storage menggunakan adapter S3-compatible. Metadata lampiran—termasuk nama file, tipe, ukuran, storage key, dan pengunggah—disimpan di PostgreSQL. Pengunduhan dilakukan melalui endpoint backend setelah pemeriksaan hak akses.

Untuk DOCX dan PPTX, backend dapat mengirim dokumen ke Gotenberg pada saat upload. Hasil konversi diperiksa sebagai PDF, lalu disimpan sebagai preview. Guru mengakses file asli, sedangkan siswa menerima PDF preview. Fitur konversi membutuhkan konfigurasi `DOCUMENT_CONVERTER_URL`, `DOCUMENT_CONVERTER_USERNAME`, dan `DOCUMENT_CONVERTER_PASSWORD`.

## 8. Kontrak API

Endpoint aplikasi berada di bawah prefix `/api/v1`. Endpoint health dan readiness tersedia pada `/healthz` dan `/readyz`, termasuk pada root path.

Kelompok API meliputi autentikasi, learning space, enrollment, konten, progres, lampiran, kuis, dan quiz attempt. Daftar endpoint, request body, parameter, serta contoh response dipelihara pada [Postman API Documentation](https://documenter.getpostman.com/view/45183766/2sBYPzWr8X) agar referensi endpoint tidak terduplikasi di dokumen ini.

Response sukses menggunakan envelope `data`, sedangkan response error menggunakan envelope `error` dengan informasi kode dan pesan kesalahan.

## 9. Deployment dan Integrasi

Branch `deploy/demo-backend` digunakan sebagai sumber deployment demo. Backend dijalankan sebagai container Docker pada Render. Dockerfile membangun binary Go, menyertakan direktori migration, menjalankan `migrate up`, lalu memulai HTTP server.

Layanan yang terhubung pada deployment demo:

- **Render** — hosting aplikasi backend.
- **Neon PostgreSQL** — penyimpanan data relasional.
- **Neon Object Storage** — penyimpanan file berbasis S3-compatible API.
- **Gotenberg** — konversi dokumen Office menjadi PDF preview.

Nilai rahasia dan kredensial layanan disediakan melalui environment variables pada platform deployment dan tidak disimpan di repository.

## 10. Batasan Implementasi

- Jenis pertanyaan kuis yang tersedia pada branch ini adalah pilihan ganda.
- Rate limiter dan pelacak kegagalan login menggunakan memori proses; statusnya tidak dibagikan antar-instance dan akan hilang ketika proses dimulai ulang.
- Konversi DOCX/PPTX menjadi PDF bergantung pada layanan Gotenberg yang dikonfigurasi dan dilakukan pada saat upload.
- Automated test yang tersedia belum mencakup seluruh alur handler, use case, object storage eksternal, dan integrasi Gotenberg.
- Eye tracking dan interaksi gaze merupakan bagian aplikasi Android, bukan bagian backend.
