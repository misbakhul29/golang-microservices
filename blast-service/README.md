# Blast Service

**Blast Service** adalah *microservice* asinkron yang bertanggung jawab penuh atas seluruh siklus pengiriman pesan notifikasi dan email massal (maupun transaksional) di dalam ekosistem Mono-gRPC. Layanan ini sangat bergantung pada **RabbitMQ** sebagai pialang pesan (*Message Broker*) untuk mencegah *bottleneck* I/O pada layanan hulu saat mengirim ribuan surel.

## ✨ Fitur & Kapabilitas

1. **Email Transaksional (OTP, Verifikasi, dll)**: Menerima muatan (*payload*) spesifik dari layanan lain (seperti *auth-service*), lalu membungkusnya sebagai tiket antrean untuk dikirim.
2. **Mass Broadcasting (Blast)**: Mendukung pengiriman siaran massal (misalnya *newsletter* atau pembaruan sistem).
3. **Dispatcher Worker**: Berperan sebagai koordinator siaran. Jika ada perintah untuk membroadcast email ke seluruh pengguna aktif, *worker* ini akan menghubungi *auth-service* melalui klien gRPC untuk meminta daftar *email* pengguna, kemudian memecahnya menjadi ribuan pesan terpisah ke dalam antrean RabbitMQ.
4. **Delivery Worker**: Kuli pengirim pesan yang hidup di latar belakang. Ia terus-menerus mendengarkan antrean RabbitMQ dan bertugas menyalurkan email secara aktual melalui protokol SMTP (menggunakan *Email Provider* seperti Mailtrap, Gmail, atau AWS SES).

## 🏗 Arsitektur dan Alur Eksekusi

Alur kerja siaran (*Broadcast Flow*) dirancang sangat asinkron:

```text
[Gateway/Admin] ---> (gRPC) ---> [Blast Handler]
                                      |
                                  (Publish)
                                      v
                                [RabbitMQ: Blast Queue]
                                      |
                                  (Consume)
                                      v
                             [Dispatcher Worker] <== (gRPC Fetch Users) ==> [Auth Service]
                                      |
                           (Publish Individual Jobs)
                                      v
                              [RabbitMQ: Email Queue]
                                      |
                                  (Consume)
                                      v
                              [Delivery Worker]
                                      |
                               (SMTP Protocol)
                                      v
                           [User Inboxes (Gmail dll)]
```

- **Blast Handler**: Pintu masuk gRPC untuk melempar instruksi siaran.
- **Dispatcher Worker**: Mengurai instruksi besar menjadi instruksi-instruksi kecil dengan bantuan *Auth Service*.
- **Delivery Worker**: Mengeksekusi pengiriman final.

## 📁 Struktur Direktori

```text
blast-service/
│
├── internal/
│   ├── broker/      # Logika produsen (Publisher) dan pengaturan RabbitMQ
│   ├── config/      # Pengaturan aplikasi & inisialisasi Environment Variables
│   ├── handler/     # gRPC Endpoint Handler (menerima instruksi blast/email)
│   ├── providers/   # Integrasi pihak ketiga (SMTP Email Provider)
│   ├── services/    # Business Logic penyusunan template dan format pesan
│   └── worker/      # Consumer RabbitMQ latar belakang (Dispatcher & Delivery)
│
├── main.go          # Application Entry Point & Worker Registration
└── .env             # Berkas env lokal (Credentials SMTP & RabbitMQ)
```

## 🛠 Teknologi & Dependensi

- **Golang**: `v1.23.1`
- **google.golang.org/grpc**: Kerangka kerja RPC untuk menerima permintaan (*requests*) dan menghubungi layanan lain.
- **RabbitMQ (AMQP)**: Mesin antrean pesan yang sangat tangguh untuk memisahkan logika I/O lambat (SMTP) dari API HTTP utama.
- **SMTP Protocol**: Standar pengiriman email (Dikelola dalam `providers`).

## 🚀 Instalasi dan Panduan Menjalankan

### Persyaratan Awal (Prerequisites)
Pastikan Anda memiliki peladen **RabbitMQ** yang sedang berjalan di mesin lokal atau *docker*. Jika tidak ada, Anda dapat memutarnya melalui docker:
```bash
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management
```

### Menjalankan Secara Lokal (Development)
1. Salin `.env.example` menjadi `.env` dan lengkapi data rahasia SMTP Anda (misalnya kata sandi aplikasi Gmail atau kredensial Mailtrap).
2. Jalankan perintah:
   ```bash
   air
   ```
3. Secara bawaan, *service* ini mengikat lalu lintas gRPC di *port* **50053**.

## ⚙️ Environment Variables (Konfigurasi)

Berkas `.env` wajib mendeklarasikan parameter berikut:

```env
PORT=50053

# Koneksi Message Broker
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# Konfigurasi Koneksi gRPC ke Service Lain
AUTH_SERVICE_URL=localhost:50051

# Konfigurasi SMTP (Credential Email Pengirim)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password
SMTP_FROM=no-reply@yourapp.com
```

## 🛡 Security Considerations

- **Credential Leakage**: Dilarang keras menaruh nilai `SMTP_PASS` asli ke dalam sistem *Version Control* (seperti GitHub). Selalu gunakan berkas `.env` yang ditambahkan ke `.gitignore`.
- **Spam / Rate Limit Protection**: Jika memakai Gmail sebagai pengirim, Anda akan cepat diblokir jika *Delivery Worker* menembakkan ribuan email per detik. Sebaiknya gunakan *delay* atau gunakan layanan surel berbayar khusus (SendGrid, AWS SES) untuk lingkungan *Production*.
- **Circuit Breaker**: *Delivery Worker* harus memiliki sistem coba lagi (*Retry Mechanism*) terbatas jika koneksi ke server SMTP gagal, dan tidak boleh mencoba berulang-ulang selamanya (*Infinite Loop*).

## 🤝 Contribution and Development Standards

1. Semua pengiriman pesan **WAJIB** melalui antrean RabbitMQ, jangan pernah memanggil eksekusi SMTP langsung (*synchronous*) dari gRPC Handler untuk menghindari kebuntuan performa (*latency/timeout*).
2. Terapkan pola **Worker Pool** di dalam `DeliveryWorker` jika antrean surel meningkat tajam, untuk mendistribusikan beban pada berbagai Goroutines.
3. Selalu bersihkan koneksi RabbitMQ secara elegan menggunakan *Graceful Shutdown* pada `main.go`.
