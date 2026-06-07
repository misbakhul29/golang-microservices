# gRPC-Gateway Service

**gRPC-Gateway** adalah *entry point* utama (*Reverse Proxy*) yang menjembatani klien eksternal (aplikasi frontend, mobile, atau pihak ketiga yang menggunakan REST/HTTP) dengan berbagai microservices internal di *backend* yang berkomunikasi secara eksklusif lewat protokol gRPC.

Layanan ini menggunakan `github.com/grpc-ecosystem/grpc-gateway/v2/runtime` untuk membaca opsi `google.api.http` di *Protobuf* dan secara otomatis menerjemahkan lalu lintas *JSON/REST* menjadi pesan *gRPC/Protobuf*. 

## ✨ Fitur & Kapabilitas

1. **REST to gRPC Transpilation**: Otomatis memetakan *HTTP requests* ke *gRPC method* yang sesuai tanpa perlu menulis ulang logika pengontrol secara manual.
2. **Unified Response Format (Custom Marshaler)**: Secara bawaan, layanan ini mencegat respons dari peladen gRPC dan membungkusnya (*wrap*) dalam standar struktur JSON terpadu agar *frontend* menerima kerangka seragam:
   ```json
   {
     "code": 200,
     "status": "OK",
     "message": "Success",
     "data": { ... payload aktual ... }
   }
   ```
3. **Unified Error Handling**: Kesalahan gRPC secara langsung akan dikonversi menjadi *HTTP Status Codes* (misalnya `gRPC NotFound` -> `HTTP 404`), dibalut rapi beserta deskripsi *error*-nya.
4. **Auto-Generated Swagger UI**: Dilengkapi fitur dokumentasi interaktif yang tertanam otomatis (`http://localhost:50000/swagger/`) yang disajikan (*served*) via `http.FileServer` dari kumpulan *file* `.swagger.json` yang dihasilkan dari *protoc*.
5. **Centralized Routing**: Bertindak sebagai pembatas arsitektur luar dan dalam dengan mengenali tiga entitas inti sejauh ini: `User Service`, `Auth Service`, dan `Blast Service`.

## 🏗 Arsitektur dan Alur Eksekusi

```text
[Client: Web/Mobile] --> HTTP/REST Request --> (Port 50000)
                                                    |
                                             [gRPC-Gateway]
                                                    | (Translasi REST -> Protobuf)
                    +-------------------------------+-------------------------------+
                    |                               |                               |
              gRPC (Port 50051)               gRPC (Port 50052)               gRPC (Port 50053)
                    |                               |                               |
             [auth-service]                  [user-service]                  [blast-service]
```

Seluruh pendirian sambungan antarservis dibangun menggunakan paket `handler.GatewayHandler` (di `gateway.go`), di mana mux mendaftarkan *endpoint handler* klien untuk masing-masing *service*.

## 📁 Struktur Direktori

```text
grpc-gateway/
│
├── internal/
│   ├── config/      # Pengaturan aplikasi & inisialisasi Environment Variables (env.go)
│   ├── handler/     # Gateway Handler, Registrasi Service (gateway.go), dan Custom Marshaler & Error Handler (response.go)
│   ├── logger/      # Instansiasi log berbasis zap (standar seluruh service)
│   └── middleware/  # (Rencana/Telah ada) Injeksi middleware API seperti Rate Limiting (ratelimit.go)
│
├── swagger/         # Berkas `.swagger.json` auto-generated untuk penyajian Swagger UI
├── tmp/             # Direktori hasil build dari live-reload Air
├── main.go          # Application Entry Point & Multiplexer gRPC-Gateway
└── .env             # Berkas env lokal
```

## 🛠 Teknologi & Dependensi

- **Golang**: `v1.23.1`
- **grpc-gateway/v2**: Mesin utama pemroses transpilasi gRPC ke JSON.
- **google.golang.org/grpc**: Kerangka kerja gRPC untuk komunikasi ke *downstream*.
- **godotenv**: Pengunggah file *environment*.
- **Air**: Pemuat *live-reload* untuk pengembangan (*development*).

## 🚀 Instalasi dan Panduan Menjalankan

### Menjalankan Secara Lokal (Development)

Pastikan seluruh layanan gRPC bawahan (`user-service`, `auth-service`, dsb.) sudah aktif terlebih dahulu.

1. Sesuaikan parameter koneksi di file `.env` (lihat bagian *Environment Variables* di bawah).
2. Jalankan instruksi *live-reload*:
   ```bash
   air
   ```
3. Secara mandiri, peladen REST sekarang siap melayani *requests* klien pada *port* **50000** (default).

## ⚙️ Environment Variables (Konfigurasi)

Berkas `.env` perlu mendeklarasikan parameter berikut:

```env
PORT=50000
NODE_ENV=development

# Konfigurasi Alamat gRPC Downstream Services
AUTH_ADDRESS=localhost:50051
USER_ADDRESS=localhost:50052
BLAST_ADDRESS=localhost:50053
```

## 📜 Dokumentasi Endpoint (Swagger)

Aplikasi melayani portal **Swagger UI** murni yang berjalan pada *route* ganda (HTTP Mux):
- Kunjungi: `http://localhost:50000/swagger/` untuk menjelajahi seluruh kontrak REST yang difasilitasi *gateway* ini.

## 🛡 Security Considerations

- **Isolasi Jaringan Pribadi**: Ke depannya, seluruh *service backend* (`auth`, `user`, dll) tidak boleh terpapar langsung ke publik. Semua beban interaksi eksternal sepenuhnya diawasi dan dilindungi di *Gateway* ini.
- **Validasi Terpusat**: Middleware untuk *Rate Limiting* dan otentikasi JWT (kalau diletakkan di *gateway level*) harus diperketat di sini untuk menjinakkan DDOS sebelum beban turun ke *microservices*.

## 🤝 Contribution and Development Standards

1. Tidak ada bisnis logika (*Business Logic*) yang diperbolehkan hidup di dalam aplikasi ini. Aplikasi ini murni berperan sebagai jembatan (*Transport Layer Gateway*).
2. Jika ada penambahan layanan gRPC baru (*microservice* baru), cukup buat *register endpoint*-nya secara pasif pada modul `internal/handler/gateway.go`.
3. Format respons (*response formatter*) adalah kontrak sistem, jadi hindari memodifikasi struktur JSON pada `CustomMarshaler` tanpa kesepakatan spesifikasi API frontend/tim menyeluruh.
