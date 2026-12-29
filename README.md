# Ocula Backend

Backend REST API untuk **Ocula**, aplikasi pembelajaran Android yang menghubungkan guru dan siswa melalui ruang belajar, materi, progress, dan kuis. Backend mengelola identitas, otorisasi, data pembelajaran, serta integrasi penyimpanan dan konversi dokumen. Fitur gaze interaction, kalibrasi mata, dan dwell selection diproses di aplikasi Android, bukan oleh backend.
> Dokumentasi ini mengacu pada branch [`deploy/demo-backend`](https://github.com/kai-zenn/Ocula-Backend/tree/deploy/demo-backend), commit `75564fa4a0e21162ab55bb62a8dc0f059b0ee6bf`.

## Links dan demo

- **Backend repository:** https://github.com/kai-zenn/Ocula-Backend
- **Branch demo:** `deploy/demo-backend`
- **Demo API:** https://ocula-backend-nwl4.onrender.com
- **Health:** `GET /healthz` · **Readiness:** `GET /readyz`
- **Android repository:** https://github.com/kai-zenn/Ocula-App
- **Android demo tag:** [`v1.0.0-demo`](https://github.com/kai-zenn/Ocula-App/tree/v1.0.0-demo)

## Pemetaan rubrik kompetisi

| Aspek | Bobot | Implementasi dalam Ocula | Bukti di README / Source Code |
|---|---:|---|---|
| Logika Code | 15 | Pemisahan handler, usecase, repository, dan alur pembelajaran | [Backend layers](#arsitektur-backend), [workflow](#core-business-workflow) |
| User Interface | 15 | UI dibangun di Android Jetpack Compose; backend menyediakan REST API | [Integrasi Android](#konteks-ocula-dan-integrasi-android) dan repository Android |
| Keamanan Aplikasi | 10 | Argon2id, JWT HS256, session refresh-token, role authorization, rate limiting | [Security](#authentication-dan-security) |
| Easy Development | 10 | Konfigurasi `.env`, Dockerfile, dan Docker Compose | [Instalasi](#instalasi-dan-local-development) |
| Kreativitas Ide | 10 | Ruang belajar, materi, kuis, dan dukungan backend untuk pembelajaran aksesibel | [Overview](#ocula-backend), [Android](#konteks-ocula-dan-integrasi-android) |
| Performa Sistem | 10 | Connection pool, request/transfer timeout, indeks, health/readiness, graceful shutdown | [Reliability](#performance-dan-reliability) |
| Pengetahuan Dasar Code | 10 | Alur request HTTP sampai penyimpanan relasional dan object storage | [Arsitektur](#arsitektur-backend) |
| Penggunaan Database | 10 | PostgreSQL, lima migration, relasi, constraint, dan transaksi | [Database](#database-design) |
| Kerapihan Code | 10 | Package per tanggung jawab, DTO, dan pengujian yang tersedia | [Struktur project](#struktur-project), [Testing](#testing-dan-code-quality) |

## Konteks Ocula dan integrasi Android

Ocula memiliki dua peran utama:
- **Guru:** login dengan email/password; mengelola learning space dan join code; membuat subject, topic, material, quiz, question, dan option; mempublikasikan materi/quiz; memantau peserta serta progress.
- **Siswa:** login dengan student code/PIN; bergabung ke learning space; membaca materi; mengirim progress; mengerjakan quiz; melihat hasil dan riwayat attempt.
Android menggunakan HTTPS REST API dengan header `Authorization: Bearer <access_token>`. Access token dipakai untuk endpoint terproteksi, sedangkan refresh token dikirim sebagai `refresh_token` ke endpoint refresh. Aplikasi mengunduh attachment materi dari backend. Untuk DOCX/PPTX, backend menyiapkan PDF preview agar cocok dengan PDF reader pada aplikasi. Gaze interaction, eye tracking, kalibrasi mata, dan dwell selection berjalan di sisi Android; backend tidak melakukan pemrosesan gaze.

## Technology stack

### Backend dan HTTP API

- **Go 1.26.0** — bahasa utama untuk seluruh service backend, business logic, dan integrasi eksternal.
- **Gin** — HTTP framework untuk routing endpoint REST, pengelompokan route berdasarkan role, dan pemasangan middleware.
- **go-playground/validator** — validasi field pada request DTO sebelum data diteruskan ke business logic.
- **Viper** — membaca konfigurasi aplikasi dari environment variables dan nilai default konfigurasi.

### Database dan data access

- **PostgreSQL 17** — relational database untuk akun, session, learning space, enrollment, konten belajar, progress, quiz, attempt, dan metadata attachment.
- **GORM** — ORM yang digunakan implementasi repository untuk operasi database.
- **pgx** — PostgreSQL driver yang digunakan oleh koneksi database.
- **golang-migrate** — menjalankan versioned SQL migrations. Skema pada branch ini memiliki lima migration utama beserta file rollback-nya.

### Authentication dan security

- **JWT HS256** — access token berisi identitas akun, role, session ID, issuer, audience, dan masa berlaku.
- **Argon2id** — hashing dan verifikasi password/PIN akun.
- **Refresh-token rotation** — refresh token acak disimpan dalam bentuk SHA-256 hash. Backend mendeteksi penggunaan ulang token yang sudah dirotasi dan dapat mencabut satu session family.
- **HTTP middleware** — menangani autentikasi, otorisasi role, request ID, logging, recovery, batas ukuran body, timeout, security headers, dan rate limiting.

### File storage dan document processing

- **Local filesystem storage** — adapter penyimpanan file lokal untuk development atau deployment yang menyediakan persistent volume.
- **AWS SDK for Go v2** — digunakan oleh adapter S3-compatible storage dengan custom endpoint dan path-style addressing.
- **Neon Object Storage** — object storage S3-compatible yang digunakan pada konfigurasi demo.
- **Gotenberg** — service eksternal untuk mengonversi dokumen DOCX/PPTX menjadi PDF preview. Backend mengirim dokumen melalui HTTP multipart request dan memvalidasi hasil PDF sebelum menyimpannya.

### Runtime dan deployment

- **Docker** — Dockerfile multi-stage membangun binary Go dan menjalankan aplikasi pada runtime image yang lebih kecil.
- **Docker Compose** — menyediakan lingkungan lokal yang terdiri dari API dan PostgreSQL, termasuk named volume untuk data database dan file.
- **Render** — platform hosting untuk demo backend. Aplikasi dijalankan dari Docker image dan menjalankan migration sebelum server HTTP dimulai.
- **Neon PostgreSQL** — database terkelola yang digunakan oleh deployment demo.


## Arsitektur backend

```mermaid
flowchart LR
    A[Android App<br/>Jetpack Compose] -->|HTTPS + Bearer token| R[Render<br/>Go + Gin API]
    R --> MW[Router / Middleware]
    MW --> H[HTTP Handler + DTO]
    H --> U[Usecase / Business Rules]
    U --> RP[Repository Interface]
    RP --> PG[PostgreSQL<br/>Neon]
    U --> FS[File Storage Adapter]
    FS --> OS[S3-compatible Object Storage<br/>Neon]
    U --> DC[Document Converter Client]
    DC --> GB[Gotenberg Service]
```

### Backend layers

| Layer | Tanggung jawab |
|---|---|
| `cmd/api`, `internal/config` | Entry point, dependency wiring, command aplikasi, environment dan validasi konfigurasi |
| `internal/delivery/http`, `internal/dto` | Router, handler, middleware, request/response contract |
| `internal/entity`, `internal/usecase` | Domain model dan aturan bisnis autentikasi, learning, enrollment, progress, quiz, attachment |
| `internal/repository`, `internal/repository/postgres` | Kontrak persistence dan implementasi PostgreSQL/GORM |
| `internal/pkgs` | Database/migration, token, password, rate limit, response/error, storage, converter |
| `internal/seed`, `migrations` | Seed akun demo dan skema SQL versioned |

Handler memproses HTTP dan memanggil usecase; usecase menjalankan aturan bisnis lewat interface repository/storage/converter. Implementasi PostgreSQL dan layanan eksternal dihubungkan di `cmd/api`, sehingga handler tidak mengelola SQL atau object storage secara langsung.

## Core business workflow

### Authentication dan session

1. Guru mengirim `email` dan `password`; siswa mengirim `student_code` dan `pin`.
2. Backend mencari akun, memverifikasi hash, memeriksa status akun, lalu membuat session.
3. Access token JWT berisi subject akun, role, session ID, issuer, audience, issue time, dan expiry.
4. Refresh token acak disimpan di database hanya sebagai SHA-256 hash. Refresh merotasi token/session; deteksi replay terhadap token yang sudah diganti mencabut satu session family.
5. Logout menerima refresh token dan mencabut session family. Setiap request terproteksi memeriksa JWT sekaligus status session dan akun di database.

### Learning space dan content

Guru membuat learning space, lalu join code. Backend menyimpan hash kode undangan; plaintext dikembalikan ketika kode dibuat. Siswa menggunakan kode tersebut untuk membuat enrollment aktif. Struktur konten adalah `learning_space → subject → topic → material`. Material baru berstatus `DRAFT`; guru mempublikasikannya agar dapat diakses siswa yang memiliki enrollment aktif.

### Document processing dan attachment

Endpoint upload menerima multipart/form-data dengan field `file`. Backend mendukung ekstensi PDF, DOCX, dan PPTX, memeriksa ekstensi serta signature awal file, dan membatasi ukuran upload. File asli disimpan melalui `IFileStorage`; metadata attachment (nama, tipe, ukuran, storage key, uploader, waktu) disimpan di PostgreSQL.
Untuk DOCX/PPTX, jika `DOCUMENT_CONVERTER_URL` beserta kredensial converter dikonfigurasi, backend mengirim file ke Gotenberg pada `/forms/convert` menggunakan Basic Auth. Hasil PDF divalidasi sebagai `application/pdf` dan dengan header `%PDF-`, kemudian disimpan sebagai object preview dengan key turunan dari storage key sumber. Guru mengunduh file original; siswa menerima PDF preview. PDF yang diunggah langsung tetap PDF. Ketika attachment dihapus dari materi DRAFT, backend menghapus metadata dan mencoba menghapus file sumber serta preview.
**Perhatian:** konversi dilakukan saat upload, bukan secara on-demand saat siswa mengunduh. File DOCX/PPTX yang diunggah saat converter belum dikonfigurasi tidak memiliki preview PDF; file tersebut perlu diunggah ulang setelah converter aktif. Jika converter gagal saat upload, backend mengembalikan error dan tidak menyelesaikan upload attachment.

### Quiz dan attempt

Guru membuat quiz di sebuah topic, membuat quiz version berstatus `DRAFT`, lalu menambahkan question dan option. Implementasi saat ini hanya mendukung `MULTIPLE_CHOICE`. Sebelum versi dipublikasikan, setiap versi harus memiliki minimal satu question; setiap question harus memiliki minimal dua option dan tepat satu option benar.
Siswa mengambil versi terpublikasi, memulai attempt dengan `quiz_version_id` dan `client_attempt_id`, lalu mengirim `answers` berupa pasangan `question_id` dan `selected_option_id`. `client_attempt_id` menjadi kunci idempotensi: pengiriman ulang ID yang sama pada enrollment dan version yang sama mengembalikan attempt yang sama. Backend memvalidasi bahwa option termasuk question yang dijawab, menghitung score dari points question, dan menyimpan hasil attempt.

## API overview

Semua endpoint aplikasi berada di prefix `/api/v1`, kecuali root health/readiness (`/healthz`, `/readyz`). Response sukses JSON menggunakan envelope `{ "data": ... }`; error menggunakan `{ "error": { "code", "message", "details", "request_id" } }`. Endpoint tanpa body mengembalikan HTTP 204.

| Kelompok | Endpoint representatif |
|---|---|
| Health | `GET /healthz`, `GET /readyz` |
| Authentication | `POST /auth/teacher/login`, `POST /auth/student/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me` |
| Teacher / learning space | `POST /teacher/learning-spaces`, `POST /teacher/learning-spaces/:id/join-codes`, `GET /teacher/learning-spaces/:id/enrollments` |
| Teacher / content | `POST /teacher/learning-spaces/:id/subjects`, `POST /teacher/subjects/:subjectId/topics`, `POST /teacher/topics/:topicId/materials`, `POST /teacher/materials/:materialId/publish` |
| Attachments | `POST/GET /teacher/materials/:materialId/attachments`, `GET /teacher/material-attachments/:attachmentId/download`, `DELETE /teacher/material-attachments/:attachmentId`, `GET /student/materials/:materialId/attachments`, `GET /student/material-attachments/:attachmentId/download` |
| Student / enrollment | `GET /student/learning-spaces`, `POST /student/enrollments`, `GET /student/learning-spaces/:id/subjects` |
| Student / learning | `GET /student/subjects/:subjectId/topics`, `GET /student/topics/:topicId/materials`, `PUT /student/enrollments/:enrollmentId/materials/:materialId/progress` |
| Quiz | `POST /teacher/topics/:topicId/quizzes`, `POST /teacher/quizzes/:quizId/versions`, `POST /teacher/quiz-versions/:versionId/questions`, `POST /teacher/quiz-questions/:questionId/options`, `POST /teacher/quiz-versions/:versionId/publish` |
| Quiz attempt | `GET /student/quizzes/:quizId`, `POST /student/enrollments/:enrollmentId/quiz-attempts`, `POST /student/enrollments/:enrollmentId/quiz-attempts/:attemptId/submit`, `GET /student/enrollments/:enrollmentId/quiz-attempts` |
Contoh payload representatif (detail validasi mengikuti DTO pada `internal/dto/request`):

```json
{
  "answers": [
    {
      "question_id": "<question-uuid>",
      "selected_option_id": "<option-uuid>"
    }
  ]
}
```

Auth response berisi `token_type`, `access_token`, `access_token_expires_in`, `refresh_token`, `refresh_token_expires_in`, dan object `user`. Simpan token di secure/local Postman variables; jangan memasukkan token atau kredensial ke repository.
Status HTTP yang umum: `200` untuk operasi baca/update/auth, `201` untuk pembuatan resource, `204` untuk logout/delete tanpa body, `400` untuk validasi, `401` untuk autentikasi/kredensial/token tidak sah, `403` untuk role/akun tidak diizinkan, `404` untuk resource yang tidak dapat diakses/ditemukan, `409` untuk konflik state/idempotency, `413` untuk body terlalu besar, `429` untuk rate limit, dan `500` untuk error internal. Status aktual per endpoint tetap ditentukan handler/usecase.

## Authentication dan security

- **Password/PIN:** di-hash dengan Argon2id menggunakan salt acak 16 byte. Parameter default pada konfigurasi adalah memory 19.456 KiB, dua iterasi, parallelism satu; production menolak konfigurasi di bawah memory/iterasi minimum yang ditetapkan kode.
- **Access token:** JWT HS256 dengan issuer dan audience tervalidasi; masa berlaku default 15 menit. Secret minimum 32 byte.
- **Refresh/session:** refresh token acak 32 byte; database hanya menyimpan hash SHA-256. Token dirotasi, session family dapat dicabut, dan access token diperiksa terhadap session/account aktif.
- **Authorization:** middleware autentikasi mengambil Bearer token; middleware role membatasi group `/teacher` dan `/student`. Usecase juga memeriksa kepemilikan resource dan enrollment pada operasi penting.
- **Login protection:** default lima request login per identifier per menit; lima kegagalan beruntun memicu lockout dengan backoff mulai 30 detik sampai maksimum 15 menit. Limiter IP default 30 request per menit diterapkan pada endpoint login dan student enrollment.
- **Rate limiter:** implementasi limiter dan failure tracker berada di memori proses. Batas ini bukan distributed rate limiting lintas beberapa instance dan reset ketika proses restart.
- **HTTP hardening:** request ID, structured logging, panic recovery, `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`, request body limit, dan timeout tersedia di middleware/server. HTTPS pada demo disediakan oleh platform hosting.
- **Secrets:** konfigurasi sensitif dibaca dari environment variables; jangan commit `.env` atau kredensial S3/Gotenberg.

## Database design

PostgreSQL dikelola melalui lima pasang migration up/down. Foreign key umumnya memakai `ON DELETE RESTRICT`; constraint, unique index, dan trigger digunakan untuk menjaga konsistensi role, join code, enrollment, progress, serta quiz answer.

| Migration | Domain / tabel utama |
|---|---|
| `000001_accounts_learning` | `accounts`, `learning_spaces`, `space_join_codes`, `enrollments`, `consent_records` |
| `000002_learning_content` | `subjects`, `topics`, `materials`, `quizzes`, `quiz_versions`, `quiz_questions`, `quiz_options` |
| `000003_learning_progress` | `material_progress`, `quiz_attempts`, `quiz_attempt_answers` |
| `000004_accessibility_devices` | `learner_accessibility_settings`, `devices`, `calibration_sessions`, `auth_sessions` |
| `000005_material_attachments` | `material_attachments` |

```mermaid
erDiagram
    ACCOUNTS ||--o{ LEARNING_SPACES : owns
    LEARNING_SPACES ||--o{ SPACE_JOIN_CODES : issues
    SPACE_JOIN_CODES ||--o{ ENROLLMENTS : used_by
    LEARNING_SPACES ||--o{ ENROLLMENTS : has
    ACCOUNTS ||--o{ ENROLLMENTS : joins
    LEARNING_SPACES ||--o{ SUBJECTS : contains
    SUBJECTS ||--o{ TOPICS : contains
    TOPICS ||--o{ MATERIALS : contains
    MATERIALS ||--o{ MATERIAL_ATTACHMENTS : has
    ENROLLMENTS ||--o{ MATERIAL_PROGRESS : tracks
    MATERIALS ||--o{ MATERIAL_PROGRESS : progress
    TOPICS ||--o{ QUIZZES : contains
    QUIZZES ||--o{ QUIZ_VERSIONS : versions
    QUIZ_VERSIONS ||--o{ QUIZ_QUESTIONS : contains
    QUIZ_QUESTIONS ||--o{ QUIZ_OPTIONS : offers
    ENROLLMENTS ||--o{ QUIZ_ATTEMPTS : attempts
    QUIZ_VERSIONS ||--o{ QUIZ_ATTEMPTS : attempted
    QUIZ_ATTEMPTS ||--o{ QUIZ_ATTEMPT_ANSWERS : records
    ACCOUNTS ||--o{ AUTH_SESSIONS : sessions
    ACCOUNTS ||--o{ CONSENT_RECORDS : consent
    ACCOUNTS ||--o| LEARNER_ACCESSIBILITY_SETTINGS : preferences
    ACCOUNTS ||--o{ CALIBRATION_SESSIONS : learner
    DEVICES ||--o{ CALIBRATION_SESSIONS : used
```

Beberapa constraint penting: email unik tanpa membedakan huruf besar/kecil; student code unik; satu enrollment aktif per siswa per learning space; hash join code unik; satu draft quiz version per quiz; satu client attempt ID unik; satu jawaban per question dalam attempt; dan trigger memvalidasi beberapa hubungan lintas learning space/version. Metadata attachment berada di PostgreSQL, sedangkan bytes file berada di object storage.

## Document processing dan file storage

`IFileStorage` menyediakan operasi `Save`, `Open`, dan `Delete`. Mode `local` menulis file ke filesystem; mode `s3` menggunakan AWS SDK for Go v2 dengan endpoint custom dan path-style addressing untuk layanan S3-compatible. Deployment demo menggunakan Neon Object Storage sesuai konfigurasi service. Object key divalidasi untuk menolak path traversal.
PostgreSQL tidak menyimpan binary attachment. Tabel `material_attachments` menyimpan `material_id`, `original_name`, `file_extension`, `mime_type`, `size_bytes`, `storage_key`, `uploaded_by_account_id`, dan timestamp. Bucket sebaiknya private; akses file diberikan melalui endpoint backend setelah pemeriksaan role, ownership, publication status, dan enrollment.

## Performance dan reliability

- Pool PostgreSQL dikonfigurasi melalui `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`, dan `DB_CONN_MAX_IDLE_TIME` (default 25 koneksi terbuka, 10 idle, 30 menit lifetime, 5 menit idle time).
- Koneksi database dicoba ulang saat startup; migrasi dijalankan oleh command `migrate up`.
- Default global request timeout 15 detik dan shutdown timeout 15 detik. Attachment memiliki batas upload default 10 MiB, maksimal 10 attachment per materi, dan transfer timeout default 120 detik.
- HTTP server menggunakan `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, dan `IdleTimeout`; handler transfer file memperpanjang read/write deadline per request.
- `/healthz` memeriksa liveness HTTP; `/readyz` melakukan ping PostgreSQL dengan timeout 2 detik dan mengembalikan 503 jika database tidak siap.
- Database logging menggunakan parameterized queries; threshold slow query yang dikonfigurasi adalah 200 ms.
- Tidak ditemukan implementasi cache pada alur backend ini. Tidak ada benchmark throughput/latency atau klaim kapasitas pengguna yang dicantumkan.

## Instalasi dan local development

### Prerequisites

- Go **1.26.0** (lihat `go.mod`).
- PostgreSQL lokal, atau Docker Engine + Docker Compose.
- Layanan S3-compatible dan Gotenberg hanya diperlukan bila ingin menjalankan alur upload DOCX/PPTX dengan PDF preview.

### Menjalankan dengan Go

```bash
git clone https://github.com/kai-zenn/Ocula-Backend.git
cd Ocula-Backend
git checkout deploy/demo-backend
cp .env.example .env
```

Sesuaikan `DATABASE_URL` dengan PostgreSQL yang dapat dijangkau dari host, buat `JWT_SECRET` acak minimal 32 byte, lalu atur variabel service eksternal bila diperlukan. Jalankan:

```bash
go mod download
go run ./cmd/api migrate up
go run ./cmd/api serve
```

Untuk membuat akun seed lokal, atur `SEED_TEACHER_PASSWORD` dan `SEED_STUDENT_PIN`, pastikan `APP_ENV` bukan `production`, lalu jalankan `go run ./cmd/api seed`. Seed hanya membuat/memastikan satu akun guru dan dua akun siswa; seed **tidak** membuat learning space, subject, topic, material, atau quiz. Akun yang sudah ada tidak otomatis diperbarui password/PIN-nya oleh seed.

### Menjalankan dengan Docker Compose

```bash
cp .env.example .env
# Atur POSTGRES_PASSWORD dan JWT_SECRET di .env

docker compose up --build -d
docker compose logs -f api
```

Compose menjalankan PostgreSQL 17 pada container `db` (port host `5433`) dengan volume `ocula_pgdata`; API dibangun dari Dockerfile, tersedia di `http://localhost:8080`, dan memakai volume `ocula_uploads` untuk mode local storage. Di dalam network Compose, API memakai hostname `db:5432`. Docker command menjalankan migrasi terlebih dahulu lalu `serve`.
Cek service lokal:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

Hentikan service dengan `docker compose down`. Volume database/file tidak dihapus kecuali dihapus secara eksplisit.

## Environment variables

Nilai default dapat dilihat di `.env.example` dan `internal/config/config.go`. Jangan menyimpan nilai secret sungguhan dalam README.

| Variable | Fungsi | Wajib / opsional |
|---|---|---|
| `APP_ENV`, `HTTP_PORT` | Mode aplikasi dan port HTTP | Default tersedia |
| `DATABASE_URL` | Koneksi PostgreSQL untuk aplikasi | Wajib |
| `MIGRATION_DATABASE_URL` | Koneksi migration; fallback ke `DATABASE_URL` bila kosong | Opsional |
| `MIGRATIONS_PATH` | Lokasi migration SQL | Default tersedia; Docker menetapkan path image |
| `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_CONN_MAX_IDLE_TIME`, `DB_LOG_LEVEL` | Pool dan logging database | Opsional |
| `JWT_SECRET`, `JWT_ISSUER`, `JWT_AUDIENCE` | Penandatanganan dan validasi token | Secret wajib; issuer/audience default tersedia |
| `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL` | Masa berlaku access dan refresh token | Default tersedia |
| `ARGON2_MEMORY_KIB`, `ARGON2_ITERATIONS`, `ARGON2_PARALLELISM` | Parameter Argon2id | Default tersedia; minimum production divalidasi |
| `RATE_LIMIT_LOGIN_PER_MINUTE`, `RATE_LIMIT_IP_PER_MINUTE` | Batas login per identifier dan request terpilih per IP | Default tersedia |
| `TRUSTED_PROXIES` | Daftar IP/CIDR proxy yang boleh memasok forwarded IP | Opsional; default tidak mempercayai proxy |
| `MAX_BODY_BYTES`, `REQUEST_TIMEOUT`, `SHUTDOWN_TIMEOUT` | Batas body, timeout request, dan graceful shutdown | Default tersedia |
| `MATERIAL_UPLOAD_DIR` | Folder storage lokal | Default tersedia |
| `MATERIAL_STORAGE_DRIVER` | `local` atau `s3` | Default `local`; set `s3` untuk object storage |
| `MATERIAL_STORAGE_BUCKET`, `AWS_ENDPOINT_URL_S3`, `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | Bucket dan kredensial object storage S3-compatible | Wajib ketika driver `s3` |
| `MATERIAL_MAX_UPLOAD_BYTES`, `MATERIAL_MAX_ATTACHMENTS`, `MATERIAL_TRANSFER_TIMEOUT` | Batas ukuran, jumlah attachment, dan timeout transfer | Default tersedia |
| `DOCUMENT_CONVERTER_URL`, `DOCUMENT_CONVERTER_USERNAME`, `DOCUMENT_CONVERTER_PASSWORD` | URL dasar dan Basic Auth Gotenberg | Opsional sebagai satu set; username/password wajib jika URL disetel |
| `SEED_TEACHER_PASSWORD`, `SEED_STUDENT_PIN` | Kredensial akun seed lokal | Default tersedia; diperlukan saat menjalankan seed |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Kredensial/database container PostgreSQL Compose | Digunakan oleh Docker Compose |
`JWT_SECRET` harus berupa secret acak dengan panjang minimal 32 byte; placeholder `.env.example` ditolak pada production. Untuk S3, gunakan kredensial dengan izin object storage yang diperlukan dan jangan commit nilainya. `DOCUMENT_CONVERTER_URL` adalah URL dasar service, bukan URL `/forms/convert`; client menambahkan route itu sendiri.

## Deployment demo

Demo API di-deploy pada Render dari branch `deploy/demo-backend` menggunakan Dockerfile. Image dibangun dengan Go 1.26, menyalin binary server dan direktori `migrations`, lalu menjalankan `/app/server migrate up` sebelum `/app/server serve`. Render meneruskan port melalui `HTTP_PORT`; konfigurasi demo memakai port service Render. HTTPS terminasi dilakukan oleh platform hosting.
Konfigurasi demo menghubungkan API ke Neon PostgreSQL, Neon Object Storage melalui adapter S3-compatible, dan Gotenberg untuk konversi DOCX/PPTX. Nama variabel yang diperlukan ada pada [Environment variables](#environment-variables). Docker startup tidak menjalankan seed. Service Gotenberg adalah service terpisah; detail kredensial dan environment internal tidak dicantumkan.
- Demo URL: https://ocula-backend-nwl4.onrender.com
- Liveness: https://ocula-backend-nwl4.onrender.com/healthz
- Readiness: https://ocula-backend-nwl4.onrender.com/readyz
Resource plan, kuota layanan gratis, waktu cold start, serta status environment variable adalah detail operasional yang dapat berubah dan tidak dijadikan klaim tetap dalam dokumentasi ini.

## Testing dan code quality

### API testing dengan Postman

Pengujian fungsional API dapat dilakukan menggunakan dokumentasi Postman Ocula yang dipublikasikan. Dokumentasi ini memuat request dan skenario untuk membantu penguji memahami endpoint, menyiapkan request, serta memeriksa response API.

- **Postman API Documentation:** https://documenter.getpostman.com/view/45183766/2sBYPzWr8X
- **Base URL demo:** `https://ocula-backend-nwl4.onrender.com/api/v1`
- Gunakan akun uji dan environment variable Postman milik penguji. Jangan memasukkan credential production atau secret deployment ke collection publik.
- Untuk pengujian upload, siapkan file fixture PDF, DOCX, dan PPTX yang valid. Untuk menguji hasil konversi, periksa bahwa file yang diunduh siswa merupakan PDF dengan signature `%PDF-`, bukan hanya mengandalkan status HTTP 200.
- Gaze interaction, eye tracking, kalibrasi, dan dwell selection tidak diuji melalui Postman karena fitur tersebut berjalan di aplikasi Android.

### Automated tests

Jalankan automated test yang tersedia di repository dengan:

```bash
go test ./...
```

Test yang dilacak pada branch ini mencakup konfigurasi/helper dan migration. `migrate_test.go` memerlukan `TEST_DATABASE_URL`; jika variabel itu tidak disetel, integration test migration akan di-skip. Test tersebut menjalankan migration up/down/up, sehingga gunakan database test terpisah yang aman untuk dibangun ulang.

Postman melengkapi automated test untuk pengujian fungsional melalui HTTP, tetapi bukan pengganti unit test dan integration test otomatis. Cakupan otomatis untuk seluruh handler/usecase, end-to-end flow, storage S3, dan integrasi nyata Gotenberg belum tersedia secara menyeluruh pada branch ini. Karena itu, keberhasilan `go test ./...` tidak boleh dianggap sebagai bukti bahwa seluruh alur demo telah diuji.

## Struktur project

```text
cmd/api/                    Entry point dan dependency wiring
internal/config/             Environment configuration
internal/delivery/http/       Router, handlers, middleware
internal/dto/                 Request dan response DTO
internal/entity/              Domain/database entities
internal/usecase/              Business logic
internal/repository/           Interfaces dan PostgreSQL implementations
internal/pkgs/                 Database, token, password, storage, converter, errors
internal/seed/                 Seed akun demo
migrations/                    Versioned SQL migrations
Dockerfile, docker-compose.yml Container dan local development
```

## Limitations dan future improvements

- Quiz hanya mendukung `MULTIPLE_CHOICE`; tipe pertanyaan lain belum diimplementasikan.
- Rate limiting tersimpan in-memory, sehingga belum dibagi antar-instance dan tidak persisten setelah restart.
- PDF preview Office dibuat saat upload. Attachment Office lama yang tidak memiliki sidecar preview perlu diunggah ulang setelah converter aktif.
- Cakupan automated test untuk handler/usecase, storage object, dan konversi eksternal masih perlu diperluas. Pengujian fungsional API dapat dilengkapi dengan Postman collection; integration test migration memerlukan database test terisolasi.
- Mode local storage bergantung pada filesystem/volume deployment; demo menggunakan object storage agar file tidak bergantung pada filesystem container.
- Monitoring, tracing terdistribusi, dan benchmark beban belum terdokumentasi sebagai implementasi di branch ini.

## License dan credits

Belum ditemukan file `LICENSE` pada branch yang didokumentasikan; lisensi repository perlu ditetapkan oleh pemilik proyek. Ocula menggunakan Go, Gin, PostgreSQL, GORM, golang-migrate, JWT, Argon2id, Docker, Render, Neon Object Storage, dan Gotenberg. Detail implementasi dan versinya mengacu pada `go.mod`, konfigurasi, serta source code branch demo.
