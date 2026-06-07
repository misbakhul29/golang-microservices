# Golang Microservices

Sebuah arsitektur peladen berbasis *Microservices* tangguh dan berskala besar yang digerakkan oleh **Golang** dan **gRPC**, terintegrasi dengan mulus ke antarmuka klien **Next.js** modern. Repositori ini merangkum rancangan sistem asinkron tingkat produksi (*production-grade*) lengkap dengan penanganan API Gateway, Otentikasi Sesi, Komunikasi Antarservis, hingga Antrean Pengiriman (*Message Queue*).

## 🏢 Arsitektur Sistem

Seluruh lalu lintas klien eksternal dikelola dan disanitasi secara terpusat oleh **gRPC-Gateway** (REST API) sebelum diterjemahkan menjadi protokol biner super cepat (Protobuf) menuju jaringan *microservices* internal.

```text
[ Web Frontend (Next.js) ]
            │
            ▼ (HTTP/REST JSON)
    ┌────────────────┐
    │  gRPC-Gateway  │ ──> (Auto-generated Swagger UI)
    └────────────────┘
            │ (gRPC / Protobuf)
    ┌───────┼───────┐
    ▼       ▼       ▼
 ┌────┐  ┌────┐  ┌─────┐
 │Auth│  │User│  │Blast│
 └────┘  └────┘  └─────┘
    │       │       │
  (DB)    (DB)  (RabbitMQ)
```

## 🧩 Ekosistem Layanan (*Services*)

Proyek ini dipisah menjadi beberapa modul repositori monorepo yang independen, masing-masing memegang wilayah kekuasaannya (*Bounded Context*):

1. **[gRPC-Gateway](./grpc-gateway/)**: *Entry point* yang melayani HTTP REST. Menerjemahkan otomatis lalu lintas JSON klien menjadi pemanggilan RPC *backend*, serta menyajikan dokumentasi Swagger secara lahiriah.
2. **[Auth Service](./auth-service/)**: Benteng keamanan yang mengelola *Sign Up*, pembuatan JWT *Access/Refresh Tokens*, integrasi Redis untuk *Blacklisting*, serta validasi kode OTP.
3. **[User Service](./user-service/)**: Layanan pengelola entitas *User*, mengurus operasi CRUD profil dan penyimpanan informasi identitas inti ke dalam PostgreSQL.
4. **[Blast Service](./blast-service/)**: Pabrik notifikasi asinkron yang bergantung pada RabbitMQ. Bertugas menelan beban lalu lintas pengiriman massal (*broadcast*) maupun surel transaksional via protokol SMTP secara aman dan tidak menghalangi kinerja API.
5. **[Frontend](./frontend/)**: Antarmuka *Web* (*Client-Side*) responsif berbasis Next.js App Router dan Mantine UI. Dilengkapi *NextAuth* (Auth.js v5) dan perlindungan berlapis di Middleware.
6. **[Proto Contracts](./proto/)**: Sumber kebenaran (*Single Source of Truth*) berupa berkas-berkas `.proto` yang mendikte antarmuka pertukaran pesan seluruh peladen gRPC lintas-bahasa.

## 🛠 Teknologi & *Tech Stack*

- **Bahasa Utama**: Go (Golang) `v1.23` & TypeScript
- **Komunikasi Transport**: gRPC & REST (grpc-gateway)
- **Message Broker**: RabbitMQ
- **Basis Data**: PostgreSQL (via GORM)
- **Cache & In-Memory Data**: Redis
- **Antarmuka Web**: Next.js 15, Mantine UI, Framer Motion
- **Otentikasi**: JWT, Auth.js v5 (NextAuth), Bcrypt

## 🚀 Panduan Menjalankan (Development)

Untuk memutar seluruh mesin di lingkungan lokal, pastikan Anda memiliki **PostgreSQL**, **Redis**, dan **RabbitMQ** yang aktif.

1. Lakukan instalasi di *folder* kontrak:
   ```bash
   cd proto && go mod tidy
   ```
2. Jalankan perintah pengembangan pada masing-masing layanan:
   ```bash
   # Terminal 1 (Auth)
   cd auth-service && air
   
   # Terminal 2 (User)
   cd user-service && air
   
   # Terminal 3 (Blast)
   cd blast-service && air
   
   # Terminal 4 (Gateway)
   cd grpc-gateway && air
   ```
3. Nyalakan antarmuka visual di *browser*:
   ```bash
   # Terminal 5 (Frontend)
   cd frontend && pnpm dev
   ```

> *Catatan: Pastikan Anda telah membuat fail `.env` pada masing-masing layanan dengan menyalin rujukan dari `example.env` (atau `.env.example`).*

## 🛡 Prinsip Pengembangan (Clean Architecture)

Proyek ini secara kaku mengimplementasikan lapisan tanggung jawab yang dipisahkan (*Separation of Concerns*). Tidak ada bisnis logika (*Business Logic*) yang bocor ke dalam Pengendali (*Handler/Controller*). Repositori dan pialang pesan ditutupi oleh *Service Layer* mutlak guna menjamin skalabilitas, kemudahan pemeliharaan, serta kemudahan *Unit Testing*.
