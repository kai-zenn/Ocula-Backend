# Ocula Backend

Ocula Backend adalah REST API untuk aplikasi pembelajaran Android **Ocula**. Backend menyediakan layanan autentikasi, ruang belajar, materi pembelajaran, pencatatan progres, kuis, dan pengelolaan lampiran. Eye tracking, kalibrasi tatapan, dan interaksi berbasis gaze diproses di aplikasi Android.

## Demo

| Layanan | Tautan |
|---|---|
| Production API | [ocula-backend-nwl4.onrender.com](https://ocula-backend-nwl4.onrender.com) |
| API Documentation | [Postman Documentation](https://documenter.getpostman.com/view/45183766/2sBYPzWr8X) |
| Health Check | [GET /healthz](https://ocula-backend-nwl4.onrender.com/healthz) |
| Readiness Check | [GET /readyz](https://ocula-backend-nwl4.onrender.com/readyz) |
| Android Application | [Ocula-App](https://github.com/kai-zenn/Ocula-App) |

**Base URL API:** `https://ocula-backend-nwl4.onrender.com/api/v1`

## Fitur

- Autentikasi guru dan siswa dengan access token JWT serta refresh-token rotation.
- Pengelolaan ruang belajar, kode undangan, dan enrollment siswa.
- Pengelolaan mata pelajaran, topik, dan materi pembelajaran.
- Pencatatan progres belajar siswa.
- Pembuatan, publikasi, dan pengerjaan kuis pilihan ganda.
- Upload dan unduh lampiran PDF, DOCX, dan PPTX.
- Pembuatan PDF preview dari dokumen DOCX/PPTX melalui Gotenberg ketika layanan konversi dikonfigurasi.

## Teknologi

**Go** dan **Gin** untuk REST API; **PostgreSQL**, **GORM**, dan **golang-migrate** untuk data; **JWT** dan **Argon2id** untuk autentikasi; serta **Docker**, **Neon Object Storage**, dan **Gotenberg** untuk deployment dan pengelolaan dokumen.

## Arsitektur

```mermaid
flowchart LR
    A[Ocula Android] -->|HTTPS / REST| B[Go + Gin API\nRender]
    B --> C[Handler dan Use Case]
    C --> D[(PostgreSQL\nNeon)]
    C --> E[Storage Adapter]
    E --> F[(Neon Object Storage)]
    C --> G[Gotenberg]
    G --> C
```

Aplikasi Android mengirim request ke REST API. Handler meneruskan proses ke use case, yang mengakses data melalui repository dan menangani file melalui storage adapter. Gotenberg digunakan untuk mengonversi dokumen Office menjadi PDF preview.

## Dokumentasi

- [Panduan Pengujian](docs/PANDUAN_PENGUJIAN.md) — prosedur mencoba demo melalui aplikasi Android dan Postman, serta pilihan menjalankan backend secara lokal.
- [Dokumentasi Teknis](docs/DOKUMENTASI_TEKNIS.md) — penjelasan arsitektur, autentikasi, model data, alur fitur, dan integrasi layanan.

## Menjalankan Secara Lokal

Backend dapat dijalankan menggunakan Docker Compose. Persyaratan dan langkah konfigurasi dijelaskan pada [Panduan Pengujian — Pengujian Lokal](docs/PANDUAN_PENGUJIAN.md#2-pengujian-lokal).
