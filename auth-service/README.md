# Auth Service

**Auth Service** adalah jantung dari seluruh manajemen identitas, keamanan sesi, dan otentikasi dalam ekosistem *mono-grpc*. Service ini dibangun di atas protokol gRPC dan bertanggung jawab mutlak atas pendaftaran pengguna, penerbitan token (*JWT*), serta manajemen siklus Verifikasi OTP dengan dukungan penyimpanan *cache* berkecepatan tinggi.

## ✨ Fitur & Kapabilitas

1. **User Registration & Login**: Proses pendaftaran pengguna baru dan pembuatan sesi masuk yang dibekali keamanan *password hashing*.
2. **Access & Refresh Tokens (JWT)**: Menerbitkan `access_token` berdurasi pendek dan `refresh_token` untuk menjaga sesi pengguna agar tetap aman namun nyaman.
3. **OTP & Account Verification**: Otomatis menerbitkan token OTP (*One Time Password*) setiap pendaftaran atau permintaan pengiriman ulang, dan menyimpannya ke dalam *database*.
4. **Asynchronous Notification**: Setiap kali kode verifikasi dibuat, layanan ini mendelegasikan tugas *email sending* dengan melempar muatan (*payload*) secara langsung ke dalam Message Broker (RabbitMQ), untuk digarap oleh `blast-service`.
5. **High-Performance Caching**: Berintegrasi dengan **Redis** untuk mengelola status validitas token (*Session Revocation/Blacklist*) dan mempercepat operasi identifikasi.

## 🏗 Arsitektur dan Alur Eksekusi

```text
[Gateway/Client]
       |
     (gRPC)
       |
+------+------+
|             |
| Auth Handler|
|             |
+------+------+
       |
+------+------+      (Publish Async)       +---------------+
|             |  ------------------------> |   RabbitMQ    |
| Auth Service|                            +---------------+
|             |  <--- (Check Token) --->   +---------------+
+------+------+                            |     Redis     |
       |                                   +---------------+
+------+------+
|             |
| UserRepository
|             |
+------+------+
       |
+------+------+
|  PostgreSQL |
+-------------+
```

1. Seluruh logika *Auth Service* dijalankan melalui perantara `AuthHandler` yang mematuhi antarmuka `AuthServiceServer` di gRPC.
2. Saat registrasi, *User Repository* menyisipkan (*insert*) kredensial dan mencetak 6-digit angka OTP acak ke PostgreSQL dengan sisa usia 5 menit.
3. Setelah OTP tercipta, *Service* melemparkan pesan ke RabbitMQ agar *Email Delivery* berjalan paralel.

## 📁 Struktur Direktori

Sesuai standar kaidah `user-global` *microservice*, struktur dibuat sebagai berikut:

```text
auth-service/
│
├── cmd/
│   ├── migration/   # Entry point untuk menjalankan Auto-Migration DB secara terpisah
│   └── seeder/      # Entry point untuk menyuntik data dummy awal ke DB
│
├── internal/
│   ├── broker/      # Jembatan pengirim muatan (Publisher) ke RabbitMQ
│   ├── config/      # Pengaturan aplikasi, inisialisasi DB, Redis, dan Environment Variables
│   ├── handler/     # Pengendali rute RPC dan validasi lapisan pertama
│   ├── logger/      # Modul log JSON konsisten
│   ├── models/      # Entitas database, struktur JWT, dan enum status
│   ├── repository/  # Data Access Layer murni (PostgreSQL & Redis Cache)
│   ├── services/    # Business logic layer yang merekatkan Repository dan Message Broker
│   └── utils/       # Fungsi pembantu eksternal (Bcrypt, JWT signing, OTP Generator)
│
├── main.go          # Application Entry Point & Dependensi gRPC Server
└── example.env      # Template variabel sistem
```

## 🛠 Teknologi & Dependensi

- **Golang**: `v1.23.1`
- **gRPC/Protobuf**: Protokol komunikasi.
- **PostgreSQL**: Melalui ORM bawaan yang kuat (GORM) untuk penyimpanan permanen.
- **Redis**: Penyimpanan sesi cepat dan penarikan akses sementara.
- **RabbitMQ**: AMQP Broker untuk komunikasi asinkron antarlayanan.
- **JWT**: Otentikasi *stateless*.
- **Bcrypt**: Keamanan *hash* kata sandi tersinambung.

## 🚀 Instalasi dan Panduan Menjalankan

### Persyaratan Awal (Prerequisites)
Pastikan instance PostgreSQL dan Redis Anda siap berjalan.

### Menjalankan Migrasi
Sebelum menyalakan server, Anda diwajibkan untuk menjalankan migrasi agar skema tabel (`users`, `verifications`, dll) terbentuk:
```bash
go run cmd/migration/main.go
```

### Menjalankan Server Secara Lokal (Development)
1. Salin `example.env` menjadi `.env` dan konfigurasikan akses *database* serta *Redis*.
2. Jalankan instruksi *live-reload*:
   ```bash
   air
   ```
3. Secara bawaan, *service* ini mengikat lalu lintas gRPC di *port* **50051**.

## ⚙️ Environment Variables (Konfigurasi)

```env
PORT=50051
NODE_ENV=development

# Database dan Cache
DATABASE_URL=postgres://postgres:admin@localhost:5432/test_auth?sslmode=disable
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# Message Broker
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# Kunci Keamanan & Enkripsi
JWT_SECRET=ptBSD4/Bftfk+4gJkMs7E53f4+NOcTtCTUYvYtfXIcc=
USER_PASSWORD_SALT=wisesa@8899
```

## 🛡 Security Considerations

- **Password Salt**: Sangat dilarang untuk mengganti `USER_PASSWORD_SALT` di tengah peluncuran (*Production*) karena akan merusak kemampuan penggunanya saat berusaha mencocokkan *hash* lama.
- **OTP Tampering**: OTP dilindungi menggunakan skema pencocokan *hash*. Pengecekan OTP dilakukan mutlak ke *database* dan OTP akan seketika dihanguskan dari baris tabel jika kode yang dimasukkan sukses untuk mencegah *replay attack*.
- **JWT Blacklisting**: Jika *refresh_token* digunakan untuk penarikan *logout*, atau dicabut paksa dari panel admin, ia wajib dimasukkan ke dalam daftar cekal (*blacklist*) Redis dengan waktu kedaluwarsa (*TTL*) otomatis seumur sisa *token*.

## 🤝 Contribution and Development Standards

1. Jangan pernah memasukkan proses bisnis di dalam level *Handler* (`internal/handler`). *Handler* hanya untuk mengurai *request protobuf* dan meneruskannya.
2. Akses *Database* dan *Cache* **HARUS** dipanggil melalui *Service Layer*. Dilarang keras *Handler* mengakses langsung modul *Repository*.
3. Patuhi kaidah *Fail-Fast Payload Validation*: Periksa integritas kata sandi dan pola email di gerbang terdepan aplikasi.
