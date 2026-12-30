# PortalNews

portalnews adalah proyek backend Go untuk portal berita. Saat ini aplikasi berjalan sebagai CLI sederhana yang membaca konfigurasi dari `.env`, lalu melakukan koneksi ke database PostgreSQL menggunakan GORM.

## Teknologi

- Go 1.24.5
- Cobra untuk command line interface
- Viper untuk membaca konfigurasi `.env` dan environment variable
- GORM sebagai ORM
- PostgreSQL sebagai database
- Zerolog untuk logging

## Struktur Proyek

```text
.
|-- cmd/                 # Definisi command CLI
|-- config/              # Konfigurasi aplikasi dan koneksi database
|-- database/            # Direktori database/migration jika dibutuhkan
|-- internal/app/        # Entry point logic aplikasi
|-- lib/                 # Helper/library internal
|-- main.go              # Entry point aplikasi Go
|-- go.mod               # Dependency dan versi Go module
`-- README.MD            # Dokumentasi proyek
```

## Prasyarat

Pastikan sudah tersedia:

- Go 1.24.5 atau versi kompatibel
- PostgreSQL
- Git

## Instalasi

Clone repository, lalu masuk ke direktori proyek:

```bash
git clone <repository-url>
cd portalnews
```

Unduh dependency Go:

```bash
go mod download
```

## Konfigurasi Environment

Aplikasi membaca konfigurasi dari file `.env` di root proyek. Buat atau sesuaikan file `.env` dengan variabel berikut:

```env
APP_ENV=development
APP_PORT=8080

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=password
DATABASE_NAME=portalnews
DATABASE_MAX_OPEN_CONNECTION=10
DB_MAX_IDLE_CONNECTION=5

JWT_SECRET_KEY=your-secret-key
JWT_ISSUER=portalnews
```

Catatan: kode saat ini membaca nilai idle connection dari `DB_MAX_IDLE_CONNECTION`.

## Menguji R2 secara lokal dengan Miniflare

Wrangler menjalankan simulasi R2 lokal tanpa membuat bucket Cloudflare atau memerlukan kredensial akun. Endpoint S3 lokal yang dipakai di sini masih eksperimental dan memerlukan Wrangler 4.115.0 atau lebih baru.

1. Pastikan Node.js dan npm tersedia, lalu dari root proyek jalankan:

   ```bash
   npx wrangler@latest dev
   ```

   Biarkan proses ini berjalan. Secara default endpoint lokalnya adalah `http://127.0.0.1:8787`.

2. Atur variabel R2 berikut di `.env` aplikasi:

   ```env
   CLOUDFLARE_R2_BUCKET_NAME=portalnews-local
   CLOUDFLARE_R2_API_KEY=local-access-key
   CLOUDFLARE_R2_API_SECRET=local-secret-key
   CLOUDFLARE_R2_ENDPOINT=http://127.0.0.1:8787/cdn-cgi/local/r2/s3
   ```

   Access key dan secret di atas adalah kredensial lokal contoh yang harus sama dengan `wrangler.jsonc`; keduanya tidak memberi akses ke bucket Cloudflare hosted. Jika memakai endpoint lokal, `CLOUDFLARE_R2_ACCOUNT_ID` tidak diperlukan. Jangan gunakan kredensial contoh ini untuk R2 hosted.

3. Jalankan aplikasi seperti biasa. Client Go memakai endpoint lokal ketika `CLOUDFLARE_R2_ENDPOINT` diisi. Jika endpoint itu kosong, client memakai endpoint R2 hosted berdasarkan `CLOUDFLARE_R2_ACCOUNT_ID`.

File `wrangler.jsonc` mengaktifkan endpoint S3 lokal untuk bucket simulasi `portalnews-local`. Data lokal disimpan Wrangler di `.wrangler/` dan tidak ikut Git.

## Menjalankan Aplikasi

Jalankan aplikasi dari root proyek:

```bash
go run .
```

Atau jalankan dengan file konfigurasi tertentu:

```bash
go run . --config .env
```

Saat berjalan, aplikasi akan:

1. Membaca konfigurasi menggunakan Viper.
2. Membuat konfigurasi aplikasi dan database.
3. Mencoba koneksi ke PostgreSQL.
4. Menghentikan proses jika koneksi database gagal.

Untuk pengujian development, aplikasi membuat akun admin jika email tersebut belum ada:

```text
Email: admin@gmail.com
Password: 12345678
```

## Build

Untuk membuat binary:

```bash
go build -o portalnews .
```

Jalankan binary:

```bash
./portalnews
```

Di Windows:

```bash
portalnews.exe
```

## Pemeriksaan Kode

Format kode:

```bash
go fmt ./...
```

Jalankan test jika sudah tersedia:

```bash
go test ./...
```

## Command CLI

Command utama aplikasi didefinisikan sebagai `core-api`.

```bash
go run .
```

Command `start` tersedia di kode, namun belum didaftarkan sebagai subcommand aktif pada root command. Saat ini root command langsung menjalankan proses start.

## migrations 

### up 
ini untuk mengeksekusi file migrasi misal membuat tabel baru, menambah kolom atau mengubah tipe data 

```bash
 migrate -database "postgres://database_name:database_password@database_host:5432/postgres" -path database/migrations up
```

### down 
membatalkan migrasi untuk berada di sebelumnya 

```bash
 migrate -database "postgres://database_name:database_password@database_host:5432/postgres" -path database/migrations down
```

### force
perbaiki struktur tabel

```bash
 migrate -database "postgres://database_name:database_password@database_host:5432/postgres" -path database/migrations force 1
```

## Catatan Pengembangan

- Jangan commit nilai rahasia seperti `JWT_SECRET_KEY` atau password database.
- Pastikan database PostgreSQL sudah berjalan sebelum menjalankan aplikasi.
- Jika koneksi database gagal, periksa kembali nilai host, port, user, password, nama database, dan hak akses user database.

##jalankan migration database
 migrate -database "postgresql://user:password@host:port/postgres?sslmode=require" -path database/migrations up  



