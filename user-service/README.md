# User Service

## 📖 Project Overview
**User Service** adalah salah satu microservice inti dalam ekosistem arsitektur backend ini. Service ini bertanggung jawab secara eksklusif untuk mengelola seluruh data pengguna (user), mulai dari pendaftaran (registrasi), pencarian data, hingga pengelolaan profil pengguna. Service ini dibangun dengan fokus pada performa, skalabilitas, dan kemudahan pemeliharaan (*maintainability*).

## ✨ Features and Capabilities
- **Registrasi Pengguna**: Pendaftaran pengguna baru dengan enkripsi kata sandi yang aman menggunakan `bcrypt`.
- **Pengambilan Data Pengguna**: Mengambil daftar seluruh pengguna atau mengambil data satu pengguna secara spesifik berdasarkan ID.
- **Validasi dan Integritas Data**: Memastikan data pengguna yang masuk sesuai dengan standar kontrak yang telah disepakati.
- **High-Performance Logging**: Logging terstruktur menggunakan Uber Zap untuk keperluan audit dan *troubleshooting* di lingkungan *production*.

## 🏗 Architecture and Execution Flow
Service ini mengadopsi pola **Clean Architecture** untuk memastikan setiap komponen (layer) memiliki tanggung jawab yang terisolasi dengan ketat:
1. **Transport Layer (`internal/handler`)**: Hanya menerima *request* berbasis gRPC (yang diteruskan dari API Gateway), memvalidasi muatan dasar, dan memberikan *response*.
2. **Business Logic Layer (`internal/services`)**: Murni memproses aturan bisnis (contoh: *hashing password*, validasi bisnis).
3. **Data Access Layer (`internal/repository`)**: Hanya bertanggung jawab untuk berinteraksi langsung dengan sistem penyimpanan (PostgreSQL). Tidak boleh ada *business logic* di area ini.

```text
[ gRPC Client / API Gateway ] 
       │
       ▼
[ Handler Layer ] ──> [ Service Layer ] ──> [ Repository Layer ] ──> [ Database ]
```

## 📂 Folder Structure Explanation
Berikut adalah struktur folder dan tanggung jawab masing-masing direktori:

- `cmd/`
  - `migration/`: Skrip eksekusi mandiri untuk menjalankan migrasi skema database (AutoMigrate).
  - `seeder/`: Skrip eksekusi mandiri untuk mengisi database dengan data awal (*dummy data*).
- `internal/`
  - `config/`: Berisi pengaturan aplikasi, koneksi ke PostgreSQL, Redis, dan *Environment Variables*.
  - `handler/`: Implementasi server gRPC (berisi pemetaan fungsi RPC ke *Service*).
  - `logger/`: Konfigurasi *structured logging* menggunakan library Zap.
  - `models/`: Definisi entitas/schema database (GORM models) untuk pengguna.
  - `repository/`: Layer yang berhubungan langsung dengan database (menjalankan *query* GORM).
  - `services/`: Memuat *business logic* dan aturan sistem.
- `main.go`: Titik masuk (*entry point*) utama untuk menjalankan aplikasi dan menginisialisasi *Dependency Injection*.

## 🛠 Technology Stack and Dependency Usage
- **Bahasa Pemrograman**: Golang `1.26.x`
- **Transport Protocol**: gRPC & Protocol Buffers (`google.golang.org/grpc`, `google.golang.org/protobuf`)
- **Database Relasional**: PostgreSQL
- **Database ORM**: GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **In-Memory Datastore**: Redis (`github.com/redis/go-redis/v9`)
- **Logging**: Uber Zap (`go.uber.org/zap`)
- **Configuration Loader**: Godotenv (`github.com/joho/godotenv`)
- **Cryptography**: Bcrypt (`golang.org/x/crypto/bcrypt`)

## 🚀 Installation and Development Setup

1. **Clone repository dan navigasi ke direktori service:**
   ```bash
   cd user-service
   ```
2. **Unduh seluruh dependency Go:**
   ```bash
   go mod tidy
   ```
3. **Konfigurasi Environment:**
   ```bash
   cp example.env .env
   ```
   *Ubah nilai di `.env` sesuai dengan konfigurasi lokal Anda.*
4. **Jalankan Aplikasi dalam Mode Development (dengan Air Hot-Reloading):**
   ```bash
   air
   ```
   *Atau jalankan secara manual:*
   ```bash
   go run main.go
   ```

## ⚙️ Environment Variables and Configuration
Service ini membutuhkan konfigurasi berikut pada file `.env` (berdasarkan `example.env`):

```env
# Port gRPC Service yang akan digunakan
PORT=50051

# Environment berjalannya sistem (development / production)
NODE_ENV=development

# Koneksi ke database PostgreSQL
DATABASE_URL=postgres://postgres:admin@localhost:5432/postgres?sslmode=disable
```

## 📡 API Contracts and Endpoint Documentation
Dokumentasi ini mengacu pada kontrak Protobuf (`user.proto`). Layanan ini tidak diekspos sebagai HTTP REST API secara langsung, melainkan dikelola via gRPC-Gateway.

**Service Name**: `UserService`

1. `GetUsers`
   - **Request**: `GetUsersRequest {}`
   - **Response**: `GetUsersResponse { repeated User users }`
2. `GetUser`
   - **Request**: `GetUserRequest { string id }`
   - **Response**: `GetUserResponse { User user }`
3. `CreateUser`
   - **Request**: 
     ```protobuf
     message CreateUserRequest {
       string first_name = 1;
       string last_name = 2;
       string email = 3;
       string password = 4;
     }
     ```
   - **Response**: `CreateUserResponse { User user }`

## 🗄 Database and Migration Flow
Service ini menggunakan pendekatan *Code-First Migration* melalui GORM `AutoMigrate`.

- **Menjalankan Migrasi Database:**
  Untuk menyinkronkan struktur `models` ke dalam *table* PostgreSQL, jalankan:
  ```bash
  go run cmd/migration/main.go
  ```
- **Menjalankan Database Seeder:**
  Untuk mengisi tabel dengan data palsu (untuk testing):
  ```bash
  go run cmd/seeder/main.go
  ```

## 📦 Build and Deployment Process
Untuk melakukan *build binary* aplikasi agar siap digunakan di *production*:

```bash
# Lakukan kompilasi untuk arsitektur server Linux
GOOS=linux GOARCH=amd64 go build -o bin/user-service main.go

# Jalankan hasil kompilasi
./bin/user-service
```

## 🐳 Docker/Containerization Setup
*(Untuk saat ini, Dockerfile belum tersedia. Jika nanti ditambahkan, pastikan menggunakan multi-stage build)*

Contoh referensi dasar untuk `Dockerfile`:
```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o user-service main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/user-service .
CMD ["./user-service"]
```

## 🧪 Testing Strategy and Execution
Pengujian aplikasi memprioritaskan metode **Unit Testing** pada layer `internal/services` dengan menggunakan *Mock Repository* agar tidak membebani I/O database.

- **Menjalankan seluruh Test:**
  ```bash
  go test ./... -v
  ```
- **Menjalankan Test dengan Coverage:**
  ```bash
  go test ./... -coverprofile=coverage.out
  go tool cover -html=coverage.out
  ```

## 🔄 CI/CD Workflow
Alur CI/CD minimal yang diharapkan sebelum melakukan *merge* kode ke *branch* utama (seperti menggunakan GitHub Actions atau GitLab CI):
1. **Linting**: Menjalankan `golangci-lint` untuk memastikan kode sesuai standar penulisan.
2. **Type/Syntax Checking**: `go build ./...`
3. **Testing**: `go test -race ./...`
4. **Build**: Pembuatan Docker image atau binary production.

## 🛡 Security Considerations
- **Password Hashing**: Kata sandi wajib di-*hash* menggunakan *Bcrypt* dengan iterasi *Cost* yang memadai. *Plain text password* sama sekali tidak boleh masuk ke layer `repository`.
- **Log Masking**: Semua PII (Personally Identifiable Information) seperti `email` atau `password` dilarang keras dicetak oleh *logger* di *production*.
- **Database Injection Prevention**: Selalu menggunakan sintaks parameterisasi `?` atau fitur ORM GORM untuk *binding* nilai ke kueri guna menangkal *SQL Injection*.

## 📈 Infrastructure and Scaling Strategy
- **Stateless Application**: Service `user-service` tidak menyimpan sesi di memori lokal, memungkinkannya untuk di-*scale-out* (horizontal) di belakang sebuah *Load Balancer* tanpa masalah sinkronisasi *state*.
- **Database Connection Pooling**: Selalu pastikan parameter *Max Open Connections* dan *Max Idle Connections* dikonfigurasi melalui objek koneksi GORM (sql.DB) agar database tidak kolaps karena *Connection Exhaustion* saat lalu lintas padat.

## 🐛 Troubleshooting and Debugging Guide
- **Gagal Konek Database / Redis:**
  - Pastikan instance PostgreSQL dan Redis sudah menyala (`docker ps`).
  - Periksa *credential* dan format DSN pada file `.env`.
- **Protobuf / gRPC Error:**
  - Jika terdapat error terkait `UnimplementedUserServiceServer`, pastikan seluruh kontrak *method* RPC pada `user.proto` sudah di-implementasikan sepenuhnya di `internal/handler/user.go`.
- **Aplikasi Crash di Production:**
  - Ubah `NODE_ENV` ke `development` sementara untuk melihat *log* yang lebih ramah mata dan tidak sekadar JSON mentah.

## 🤝 Contribution and Development Standards
1. Ikuti prinsip penamaan standar bahasa pemrograman Go (*camelCase* untuk *private*, *PascalCase* untuk *exported/public*).
2. Terapkan pola **Dependency Injection** pada struktur `main.go`. Hindari penggunaan *Global Variables* untuk *state* aplikasi.
3. Selalu buat file migrasi jika menambahkan model baru dan jangan memodifikasi langsung struktur database tanpa sepengetahuan tim.
4. Kode harus lolos pengujian *unit test* dan linter sebelum diterbitkan.
