# Presensi Golang

API sederhana untuk fitur presensi karyawan (clock-in dan clock-out) menggunakan Gin, GORM, dan SQLite.

## Fitur

- Clock-in harian per user
- Clock-out harian per user
- Validasi agar tidak double clock-in/clock-out di hari yang sama
- Penentuan status clock-in: `ON_TIME` atau `LATE` berdasarkan jam mulai shift user
- Rate limiter per IP untuk endpoint presensi
- Auto migrate database saat aplikasi dijalankan
- Seeder data awal (shift dan 1 user)

## Tech Stack

- Go
- Gin (`github.com/gin-gonic/gin`)
- GORM (`gorm.io/gorm`)
- SQLite (`gorm.io/driver/sqlite`)

## Prasyarat

- Go `1.25.0`

## Setup Project

1. Masuk ke folder project:

```bash
cd /presensi-golang
```

2. Download dependency:

```bash
go mod tidy
```

## Menjalankan Aplikasi

Jalankan server:

```bash
go run main.go
```

Jika sukses, server berjalan di:

- `http://localhost:8080`

Saat pertama kali dijalankan, file database SQLite `attendance.db` akan dibuat otomatis di root project.

## Seeder Data Awal

Aplikasi akan mengisi data awal jika tabel masih kosong:

- Shift:
  - Shift Pagi (`08:00 - 17:00`)
  - Shift Siang (`13:00 - 22:00`)
- User:
  - `id: 1`
  - `name: Apri`
  - `email: apri@example.com`
  - `shift_id: 1`

## Endpoint API

Base path:

- `/api/attendance`

### 1) Clock In

- Method: `POST`
- URL: `/api/attendance/clock-in`
- Body JSON:

```json
{
  "user_id": 1
}
```

Contoh cURL:

```bash
curl -X POST http://localhost:8080/api/attendance/clock-in \
  -H "Content-Type: application/json" \
  -d '{"user_id":1}'
```

### 2) Clock Out

- Method: `POST`
- URL: `/api/attendance/clock-out`
- Body JSON:

```json
{
  "user_id": 1
}
```

Contoh cURL:

```bash
curl -X POST http://localhost:8080/api/attendance/clock-out \
  -H "Content-Type: application/json" \
  -d '{"user_id":1}'
```

## Format Response

Semua endpoint mengembalikan format umum:

```json
{
  "success": true,
  "message": "clock-in berhasil",
  "data": {}
}
```

## Rate Limiter

Endpoint di bawah `/api/attendance` menggunakan rate limiter per IP:

- Burst: `5` request
- Refill: `1` token setiap `12` detik

Jika melewati batas, API akan mengembalikan HTTP `429 Too Many Requests`.

## Struktur Folder Singkat

```text
.
├── main.go
├── go.mod
└── src
    ├── handler
    ├── middleware
    ├── model
    ├── repository
    └── request
```