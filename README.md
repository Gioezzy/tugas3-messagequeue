# Simulasi Message Queue (Notification Service)

Proyek ini adalah simulasi sederhana sistem antrean pesan (Message Queue) menggunakan **Golang** dan **RabbitMQ** untuk mendemonstrasikan kasus penggunaan *Notification Service* (mengirim pesan SMS, Email, dan FCM secara asinkron ketika ada pesanan masuk).

## Persyaratan Sistem
1. Golang (1.18+)
2. RabbitMQ Server (berjalan di background pada `localhost:5672`)

## Struktur File
- `internal/models/notification.go`: Definisi struktur data pesanan yang dipakai bersama.
- `producer/main.go`: API server yang menerima pesanan HTTP dan mengirim pesan ke RabbitMQ.
- `consumer/main.go`: Worker di belakang layar yang menerima pesan RabbitMQ dan memproses notifikasi.

## Cara Menjalankan

### Langkah 1: Jalankan Consumer (Worker)
Buka terminal baru, masuk ke direktori proyek ini, lalu ketik:
```bash
go run consumer/main.go
```
Anda akan melihat log bahwa ke-3 worker (SMS, EMAIL, dan FCM) siap mendengarkan pesan. Biarkan terminal ini tetap terbuka.

### Langkah 2: Jalankan Producer (API Server)
Buka terminal kedua, masuk ke direktori proyek ini, lalu ketik:
```bash
go run producer/main.go
```
API server sekarang berjalan di `http://localhost:8080`.

### Langkah 3: Uji Sistem (Kirim Notifikasi)
Gunakan aplikasi seperti Postman, atau jalankan perintah `curl` berikut di terminal baru untuk mengirim pesanan (pastikan payload JSON valid tanpa salah sintaks):

```bash
curl -X POST http://localhost:8080/order \
-H "Content-Type: application/json" \
-d '{
  "order_id": "ORD-12345",
  "product_name": "Laptop Gaming",
  "quantity": 1,
  "seller_id": "SEL-001",
  "customer_id": "CUS-999"
}'
```

**Hasil:**
- Di terminal `curl` / Postman, respons akan muncul instan (menunjukkan bahwa API tidak menunggu notifikasi terkirim sepenuhnya).
- Di terminal **Consumer**, Anda akan melihat proses pengiriman notifikasi dari ketiga worker (berjalan di background dengan jeda simulasi 2 detik).
