# Order Service API

REST API sederhana untuk mengelola akun pengguna, produk, dan pemesanan produk. API dibuat dengan Go. PostgreSQL menyimpan data, GORM mengelola akses database, dan JWT melindungi endpoint yang memerlukan autentikasi.

## Daftar isi

- [Fitur](#fitur)
- [Teknologi dan alat](#teknologi-dan-alat)
- [Struktur proyek](#struktur-proyek)
- [Persyaratan](#persyaratan)
- [Konfigurasi](#konfigurasi)
- [Menjalankan aplikasi](#menjalankan-aplikasi)
- [Autentikasi](#autentikasi)
- [Model data](#model-data)
- [Endpoint API](#endpoint-api)
- [Contoh alur penggunaan](#contoh-alur-penggunaan)
- [Perilaku khusus dan catatan](#perilaku-khusus-dan-catatan)

## Fitur

- Registrasi pengguna dan login.
- Hash password menggunakan bcrypt.
- Autentikasi endpoint menggunakan Bearer JWT.
- Melihat daftar dan detail produk tanpa login.
- Membuat, memperbarui, dan menghapus produk milik pengguna yang login.
- Membuat order dengan pemeriksaan dan pengurangan stok.
- Melihat order milik pengguna yang login.
- Membatalkan order pending dan mengembalikan stok produk.

## Teknologi dan alat

| Teknologi | Kegunaan |
| --- | --- |
| Go (`go.mod`: `go 1.27.0`) | Bahasa dan runtime aplikasi. |
| Gin (`github.com/gin-gonic/gin`) | HTTP router, middleware, binding request JSON, dan response JSON. |
| PostgreSQL | Database relasional. Database harus tersedia sebelum aplikasi dijalankan. |
| GORM (`gorm.io/gorm`) | ORM untuk operasi database dan migrasi model saat startup. |
| GORM PostgreSQL driver (`gorm.io/driver/postgres`) | Koneksi antara GORM dan PostgreSQL; driver menggunakan pgx. |
| JWT (`github.com/golang-jwt/jwt/v5`) | Penerbitan dan validasi token autentikasi. |
| bcrypt (`golang.org/x/crypto/bcrypt`) | Hash password sebelum disimpan ke database. |
| godotenv (`github.com/joho/godotenv`) | Memuat konfigurasi dari file `.env` saat aplikasi dimulai. |

## Struktur proyek

```text
.
├── config/
│   └── db.go                       # Koneksi PostgreSQL dan AutoMigrate
├── controllers/
│   ├── order_controller.go         # Pembuatan, pembacaan, dan pembatalan order
│   ├── product_controller.go       # Operasi produk
│   └── user_controller.go          # Registrasi, login, dan profil pengguna
├── middleware/
│   └── auth_middleware.go          # Validasi Bearer JWT
├── models/
│   ├── order.go                    # Model order
│   ├── product.go                  # Model produk
│   └── user.go                     # Model pengguna
├── main.go                         # Inisialisasi dan route HTTP
├── go.mod                          # Modul dan versi dependency Go
└── README.md
```

## Persyaratan

- Go versi 1.27.0 atau versi yang kompatibel dengan directive pada `go.mod`.
- Server PostgreSQL yang dapat dijangkau dari aplikasi.
- Database PostgreSQL sudah dibuat. `AutoMigrate` membuat atau menyesuaikan tabel, tetapi tidak membuat server atau database PostgreSQL.

## Konfigurasi

Buat file `.env` di direktori utama proyek. Isi dengan DSN database dan secret JWT milik lingkungan Anda:

```env
DATABASE_URI="host=localhost user=postgres password=GANTI_PASSWORD dbname=order_service port=5432 sslmode=disable TimeZone=Asia/Jakarta"
JWT_SECRET="GANTI_DENGAN_SECRET_RANDOM_YANG_PANJANG"
```

| Variabel | Wajib | Keterangan |
| --- | --- | --- |
| `DATABASE_URI` | Ya | DSN PostgreSQL yang dibaca GORM. Sesuaikan host, user, password, nama database, port, dan opsi TLS dengan konfigurasi Anda. |
| `JWT_SECRET` | Ya | Secret yang dipakai untuk menandatangani serta memvalidasi JWT. Gunakan nilai acak dan rahasiakan. |

`main.go` memanggil `godotenv.Load()` dan menghentikan aplikasi jika `.env` tidak dapat dimuat. Jangan masukkan secret atau kredensial nyata ke README atau repository publik. File `.env` yang digunakan secara lokal sebaiknya tidak di-commit.

## Menjalankan aplikasi

Dari direktori utama proyek:

```bash
go mod download
go run .
```

Saat startup, aplikasi memuat `.env`, membuka koneksi PostgreSQL, lalu menjalankan `AutoMigrate` untuk model `Product`, `User`, dan `Order`. Jika konfigurasi atau koneksi database gagal, aplikasi berhenti dengan pesan error.

Server mendengarkan pada port `8080`:

```text
http://localhost:8080
```

Semua route API menggunakan prefix `/api`.

## Autentikasi

1. Daftarkan akun melalui `POST /api/auth/register`.
2. Login melalui `POST /api/auth/login` untuk memperoleh JWT.
3. Sertakan token pada endpoint yang dilindungi dengan header berikut:

   ```http
   Authorization: Bearer <token>
   ```

Token ditandatangani menggunakan HMAC SHA-256 (`HS256`) dan memiliki masa berlaku tujuh hari. Middleware membaca ID pengguna dari claim `sub` dan menyimpannya pada konteks Gin sebagai `userID`.

Password disimpan dalam bentuk hash bcrypt. Field password pada model pengguna tidak dikirim sebagai JSON.

## Model data

Semua model menyematkan `gorm.Model`, yang menyediakan `ID`, `CreatedAt`, `UpdatedAt`, dan `DeletedAt`.

### User

- `Name`: nama pengguna.
- `Email`: alamat email.
- `Password`: hash password; tidak diekspos pada JSON.
- Relasi `Products`: produk yang dimiliki pengguna.

### Product

- `Name`: nama produk.
- `Description`: deskripsi produk.
- `Stock`: jumlah stok.
- `UserID`: ID pemilik produk, diambil dari pengguna yang terautentikasi saat produk dibuat.
- `DateTime`: tanggal/waktu terkait produk.
- Relasi ke `User` tidak disertakan pada JSON produk.

### Order

- `OrderCode`: kode order yang dibuat oleh server.
- `Quantity`: jumlah produk yang dipesan.
- `UserID`: ID pengguna pembuat order.
- `ProductID`: ID produk yang dipesan.
- `Status`: status order; nilai awal dari GORM adalah `pending`.
- Relasi ke `User` dan `Product`.

## Endpoint API

Base URL lokal: `http://localhost:8080/api`.

| Method | Endpoint | Auth | Keterangan |
| --- | --- | --- | --- |
| `POST` | `/auth/register` | Tidak | Membuat akun. `name`, `email`, dan `password` wajib; password minimal 6 karakter. |
| `POST` | `/auth/login` | Tidak | Memeriksa kredensial dan mengembalikan JWT. |
| `GET` | `/auth/me` | Ya | Mengambil informasi pengguna yang sedang login. |
| `GET` | `/products` | Tidak | Mengambil daftar produk. |
| `GET` | `/products/:id` | Tidak | Mengambil detail produk berdasarkan ID. |
| `POST` | `/products` | Ya | Membuat produk untuk pengguna yang login. |
| `PUT` | `/products/:id` | Ya | Memperbarui produk milik pengguna yang login. |
| `DELETE` | `/products/:id` | Ya | Menghapus permanen produk milik pengguna yang login. |
| `POST` | `/order` | Ya | Membuat order dan mengurangi stok produk. |
| `GET` | `/order` | Ya | Mengambil semua order milik pengguna yang login, terbaru lebih dahulu. |
| `GET` | `/order/:id` | Ya | Mengambil detail order milik pengguna yang login. |
| `PUT` | `/order/:id/cancel` | Ya | Membatalkan order pending dan mengembalikan stok. |

### Request body

**Registrasi — `POST /api/auth/register`**

```json
{
  "name": "Ayu",
  "email": "ayu@example.com",
  "password": "password-minimal-6"
}
```

**Login — `POST /api/auth/login`**

```json
{
  "email": "ayu@example.com",
  "password": "password-minimal-6"
}
```

Response sukses login mencakup `message`, `token`, dan data `user`.

**Membuat atau memperbarui produk — `POST /api/products` atau `PUT /api/products/:id`**

```json
{
  "name": "Keyboard",
  "description": "Keyboard mekanis",
  "stock": 10,
  "datetime": "2026-11-30T10:00:00+07:00"
}
```

Field `name`, `description`, `stock`, dan `datetime` memiliki validasi `required` pada model. Pemilik produk ditentukan dari JWT, bukan dari body request.

**Membuat order — `POST /api/order`**

```json
{
  "productId": 1,
  "quantity": 2
}
```

`quantity` harus lebih dari nol. `productId` harus merujuk ke produk yang tersedia.

## Contoh alur penggunaan

Contoh berikut menggunakan `curl`. Ganti URL, email, password, ID produk, dan nilai lain sesuai data Anda.

### 1. Registrasi dan login

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Ayu","email":"ayu@example.com","password":"password-minimal-6"}'
```

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ayu@example.com","password":"password-minimal-6"}'
```

Salin nilai `token` dari response login.

### 2. Melihat produk publik

```bash
curl http://localhost:8080/api/products
```

### 3. Membuat produk dengan token

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Keyboard","description":"Keyboard mekanis","stock":10,"datetime":"2026-11-30T10:00:00+07:00"}'
```

### 4. Membuat dan melihat order

```bash
curl -X POST http://localhost:8080/api/order \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"productId":1,"quantity":2}'
```

```bash
curl http://localhost:8080/api/order \
  -H "Authorization: Bearer <token>"
```

## Perilaku khusus dan catatan

- **Order bersifat transaksional.** Pembuatan order mengunci row produk dengan `SELECT ... FOR UPDATE`, memeriksa stok, mengurangi stok, dan menyimpan order dalam transaksi. Jika operasi gagal, perubahan transaksi dibatalkan.
- **Kode order dibuat otomatis** dengan pola `OR-YYYYMMDDP<productId>U<userId>`.
- **Pembatalan order mengembalikan stok.** Hanya pemilik order dengan status `pending` yang dapat membatalkannya. Status kemudian menjadi `cancelled`.
- **Akses data order dibatasi berdasarkan pengguna.** Endpoint daftar dan detail order menyaring berdasarkan `user_id`; pembatalan juga memeriksa kepemilikan order.
- **Operasi produk memeriksa kepemilikan.** Pengguna hanya dapat memperbarui atau menghapus produk miliknya. Route daftar dan detail produk bersifat publik.
- **Penghapusan produk bersifat permanen.** Controller memakai `Unscoped()` untuk menghapus produk, sehingga penghapusan tidak menggunakan soft delete GORM.
- **Tabel disinkronkan saat startup.** `AutoMigrate` berjalan setiap aplikasi mulai. Untuk penerapan dengan banyak instance, jalankan perubahan skema secara terkoordinasi sebelum semua instance melayani traffic.
- **Prepared statement PostgreSQL dinonaktifkan.** Koneksi diinisialisasi dengan `PreferSimpleProtocol: true`. Ini menghindari implicit prepared statement cache pada driver pgx dan membantu mencegah error PostgreSQL `cached plan must not change result type` setelah perubahan bentuk tabel. Konsekuensinya, jalur implicit prepared statement tidak digunakan.
- **Port server tetap.** Aplikasi memanggil `server.Run(":8080")`; port belum diatur melalui environment variable.

## Respons error

Format respons error umumnya berupa JSON dengan field `error`, contohnya:

```json
{
  "error": "token tidak valid"
}
```

Status HTTP bergantung pada endpoint. Secara umum, validasi request menghasilkan `400`, autentikasi gagal menghasilkan `401`, data yang tidak ditemukan menghasilkan `404`, akses pemilik yang ditolak menghasilkan `403`, dan kegagalan internal menghasilkan `500`.
