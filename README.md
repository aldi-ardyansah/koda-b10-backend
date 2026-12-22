# koda-b10-backend

Backend Go menggunakan Gin, PostgreSQL (`pgxpool`), dan pola layered architecture: router, controller, service, repository, DTO, dan model.

## Konfigurasi

Salin `.env.example` menjadi `.env`, lalu isi kredensial PostgreSQL milikmu.

```env
DB_USER=your_postgres_user
DB_PASS=your_postgres_password
DB_PORT=5432
DB_HOST=localhost
DB_NAME=aldidb
APP_PORT=9000
```

Jalankan migration untuk tabel users:

```powershell
Get-Content .\migrations\001_create_users.sql -Raw | docker exec -i aldidb psql -U aldi_ardyansah -d aldidb
```

Sesuaikan nama container, user, dan database jika berbeda. Tabel `users` menyimpan `password_hash`, bukan password asli.

## Menjalankan server

```powershell
go mod tidy
go run main.go
```

API berjalan di `http://localhost:9000`.

## Endpoint users

| Method | Endpoint | Auth |
|---|---|---|
| POST | `/users/register` | Public |
| POST | `/users/login` | Public |
| GET | `/users` | `Authorization: hello` |
| GET | `/users/:id` | `Authorization: hello` |
| POST | `/users` | `Authorization: hello` |
| PUT | `/users/:id` | `Authorization: hello` |
| DELETE | `/users/:id` | `Authorization: hello` |

Header `Authorization: hello` adalah mekanisme latihan sesuai requirement, bukan autentikasi aman untuk production. Untuk aplikasi nyata, ganti dengan token yang diverifikasi (misalnya JWT) dan otorisasi berbasis user/role.

CORS mengizinkan origin `http://localhost:5173` dan header `Authorization`.

## Catatan

Jalankan `migrations/001_create_users.sql` satu kali sebelum menggunakan endpoint users. Endpoint movies yang sudah ada tetap dipertahankan.
