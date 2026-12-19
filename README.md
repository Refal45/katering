# DapurDana

**Kelola Dapur, Bangun Masa Depan Finansial.**

DapurDana adalah platform pembukuan digital dan profil keuangan untuk UMKM katering. Aplikasi ini dirancang untuk menghubungkan aktivitas operasional usaha—pesanan, pemasukan, pengeluaran, dan bukti transaksi—dengan laporan keuangan serta proses pengajuan pembiayaan.

**Konsep:** Digital Bookkeeping & SME Credit Profile

## Daftar Isi

- [Tentang Proyek](#tentang-proyek)
- [Permasalahan](#permasalahan)
- [Solusi](#solusi)
- [Role Pengguna](#role-pengguna)
- [Fitur Utama](#fitur-utama)
- [Teknologi](#teknologi)
- [Struktur Repository](#struktur-repository)
- [Persyaratan](#persyaratan)
- [Menjalankan Proyek](#menjalankan-proyek)
- [Konfigurasi Database](#konfigurasi-database)
- [AI Service](#ai-service)
- [Dokumentasi](#dokumentasi)
- [Status Pengembangan](#status-pengembangan)
- [Keamanan dan Privasi](#keamanan-dan-privasi)
- [Kontribusi](#kontribusi)

## Tentang Proyek

UMKM katering sering kali masih menggunakan pencatatan manual sehingga transaksi sulit ditelusuri dan laporan keuangan tidak selalu tersedia. Kondisi tersebut dapat menyulitkan pemilik usaha ketika ingin memahami kondisi bisnis atau menyiapkan dokumen pendukung pengajuan pembiayaan.

DapurDana dikembangkan untuk membantu proses pencatatan menjadi lebih terstruktur, menyediakan ringkasan keuangan, dan membentuk Digital Credit Profile berdasarkan data usaha yang tercatat.

DapurDana bukan bank atau lembaga pemberi pinjaman. Keputusan pembiayaan tetap berada pada lembaga pembiayaan.

## Permasalahan

- Pencatatan pemasukan dan pengeluaran masih manual.
- Pemilik usaha kesulitan memantau kondisi keuangan.
- Bukti pembayaran dan transaksi tersebar.
- Pesanan dan pembayaran belum tentu tercatat secara terhubung.
- Laporan keuangan sulit disiapkan.
- Rekam jejak keuangan usaha belum tersusun dengan baik untuk mendukung pengajuan pembiayaan.

## Solusi

DapurDana menyediakan:

1. Pembukuan digital untuk pemasukan dan pengeluaran.
2. Pengelolaan pesanan dan pembayaran katering.
3. Penyimpanan bukti transaksi.
4. Dashboard dan laporan keuangan.
5. Digital Credit Profile sebagai dokumen pendukung pengajuan pembiayaan.
6. Analisis berbantuan AI sesuai kebutuhan setiap role.

## Role Pengguna

| Role | Deskripsi |
|---|---|
| Owner (Pemilik Katering) | Memantau bisnis, melihat keuangan dan laporan, mengajukan pembiayaan, serta menggunakan AI Business Assistant |
| Admin Keuangan | Mencatat pemasukan dan pengeluaran, mengelola pesanan dan bukti transaksi, serta menyusun laporan |
| Kreditur | Memeriksa pemohon dan laporan, menggunakan AI Credit Risk Analyzer sebagai pendukung analisis, serta menetapkan keputusan pembiayaan |

## Fitur Utama

### Owner

- Dashboard kondisi bisnis dan keuangan.
- Profil usaha.
- Pemantauan pemasukan, pengeluaran, dan saldo/selisih kas.
- Laporan laba rugi dan arus kas.
- Pengajuan pembiayaan dan pemantauan status.
- AI Business Assistant.
- Notifikasi dan pengaturan akun.

### Admin Keuangan

- Dashboard transaksi.
- Pencatatan pemasukan.
- Pencatatan pengeluaran.
- Pengelolaan pesanan dan pembayaran.
- Upload bukti transaksi.
- Laporan transaksi harian dan bulanan.
- AI Financial Analyzer.
- Notifikasi dan pengaturan akun.

### Kreditur

- Dashboard pengajuan.
- Data pemohon dan profil usaha.
- Pemeriksaan laporan keuangan.
- Pengelolaan pengajuan pembiayaan.
- AI Credit Risk Analyzer.
- Verifikasi dan keputusan.
- Riwayat pembiayaan.
- Notifikasi dan pengaturan profil lembaga.

## Pembagian AI

| Modul AI | Pengguna | Kegunaan |
|---|---|---|
| AI Business Assistant | Owner | Memberikan insight dan saran pengembangan usaha berdasarkan data |
| AI Financial Analyzer | Admin Keuangan | Membantu klasifikasi, pemeriksaan, dan ringkasan transaksi |
| AI Credit Risk Analyzer | Kreditur | Membantu analisis awal kondisi keuangan dan risiko pembiayaan |

AI berfungsi sebagai alat bantu. Hasil AI perlu ditinjau manusia. AI tidak mengubah transaksi tanpa konfirmasi dan tidak mengambil keputusan persetujuan atau penolakan pembiayaan secara otomatis.

## Teknologi

| Komponen | Teknologi |
|---|---|
| Backend | Golang |
| Database | MySQL |
| Frontend | HTML, CSS, JavaScript |
| Template | Go HTML Templates |
| AI Service (rencana) | Python |
| Analisis data (rencana) | Pandas |
| Machine Learning (rencana) | Scikit-learn |
| API AI (rencana) | FastAPI |

> Teknologi AI di atas merupakan rencana pengembangan. Implementasi aktual bergantung pada isi folder `ai-service/` dan konfigurasi proyek.

## Struktur Repository

```text
katering/
├── go.mod
├── go.sum
├── main.go
├── PRD-DapurDana.md
├── README.md
├── admin/
│   ├── handler.go
│   ├── model.go
│   └── repository.go
├── ai-service/
├── auth/
│   ├── handler.go
│   ├── model.go
│   └── repository.go
├── database/
│   └── koneksi.go
├── kreditur/
│   ├── handler.go
│   ├── model.go
│   └── repository.go
├── owner/
│   ├── handler.go
│   ├── model.go
│   └── repository.go
├── publik/
│   ├── handler.go
│   ├── model.go
│   └── repository.go
├── static/
├── templates/
│   ├── admin/
│   ├── auth/
│   ├── kreditur/
│   ├── owner/
│   └── publik/
└── uploads/
```

### Fungsi direktori

- `admin/` — handler, model, dan repository Admin Keuangan.
- `ai-service/` — lokasi pengembangan layanan AI.
- `auth/` — autentikasi dan pengelolaan akun.
- `database/` — koneksi database.
- `kreditur/` — fitur pemeriksaan pengajuan pembiayaan.
- `owner/` — fitur pemilik usaha.
- `publik/` — halaman publik.
- `static/` — aset CSS, JavaScript, gambar, dan SVG.
- `templates/` — template HTML berdasarkan role.
- `uploads/` — lokasi file yang diunggah; file sensitif harus dilindungi dari akses publik.

## Persyaratan

Pastikan perangkat sudah memiliki:

- Go versi yang sesuai dengan deklarasi pada `go.mod`.
- MySQL Server.
- Git.
- Browser modern.

Periksa versi Go:

```bash
go version
```

## Menjalankan Proyek

1. Clone repository:

```bash
git clone <URL-REPOSITORY>
```

2. Masuk ke direktori proyek:

```bash
cd katering
```

3. Unduh dependency:

```bash
go mod download
```

4. Siapkan database MySQL sesuai konfigurasi aplikasi.

5. Periksa konfigurasi koneksi database pada `database/koneksi.go`. Sesuaikan host, port, nama database, username, dan password melalui mekanisme konfigurasi yang digunakan proyek.

6. Jalankan aplikasi:

```bash
go run .
```

7. Buka alamat lokal yang ditampilkan oleh aplikasi di terminal. DapurDana menggunakan port `8081` agar tidak bertabrakan dengan Kopi Kita yang menggunakan port `8080`:

```text
http://localhost:8081
```

> Port dan cara konfigurasi aktual mengikuti implementasi `main.go` dan `database/koneksi.go`.

## Konfigurasi Database

DapurDana menggunakan MySQL sebagai database utama.

Sebelum menjalankan aplikasi:

1. Jalankan MySQL Server.
2. Buat database untuk proyek.
3. Sesuaikan konfigurasi koneksi di `database/koneksi.go`.
4. Pastikan struktur tabel atau proses migrasi database sudah tersedia.
5. Jalankan aplikasi dan periksa koneksi database.

**Catatan:** Nama database, nama tabel, kredensial, dan skema aktual belum dicantumkan di README ini karena harus mengikuti konfigurasi dan kode proyek yang benar. Jangan mengunggah password atau kredensial database ke repository publik.

## AI Service

Folder `ai-service/` disiapkan untuk pengembangan layanan AI menggunakan Python.

Rencana modul:

```text
ai-service/
├── business-assistant/
├── financial-analyzer/
└── credit-risk-analyzer/
```

Rencana fungsi:

- **Business Assistant:** analisis tren keuangan dan saran pengembangan usaha.
- **Financial Analyzer:** saran kategori transaksi, pemeriksaan data, dan OCR opsional.
- **Credit Risk Analyzer:** analisis awal arus kas dan indikator keuangan untuk membantu peninjauan kreditur.

AI Service direncanakan berkomunikasi dengan backend Golang melalui REST API. Struktur dan endpoint final akan ditentukan saat implementasi.

## Dokumentasi

- [Product Requirements Document (PRD)](PRD-DapurDana.md) — kebutuhan produk, role, fitur, alur bisnis, AI, database, arsitektur, dan roadmap.

## Status Pengembangan

Repository saat ini memiliki fondasi aplikasi Golang dengan modul:

- Admin.
- Auth.
- Database.
- Kreditur.
- Owner.
- Publik.
- Templates dan static assets.
- Direktori `ai-service/` sebagai tempat pengembangan AI.

Keberadaan folder atau file tidak otomatis berarti seluruh fitur telah selesai. Status implementasi setiap fitur perlu diperbarui berdasarkan kode dan hasil pengujian aktual.

## Keamanan dan Privasi

- Jangan menyimpan password, API key, atau kredensial database di repository.
- Gunakan hashing password yang aman.
- Terapkan pemeriksaan role dan kepemilikan data pada setiap endpoint.
- Lindungi bukti transaksi dan dokumen pengajuan.
- Catat perubahan transaksi dan keputusan pembiayaan.
- Bagikan data kepada kreditur hanya melalui proses dan persetujuan yang sesuai.
- Jangan gunakan hasil AI sebagai satu-satunya dasar keputusan pembiayaan.

## Kontribusi

Kontribusi pengembangan dapat dilakukan melalui:

1. Fork repository.
2. Buat branch fitur.
3. Implementasikan perubahan.
4. Jalankan pengujian.
5. Buat pull request dengan deskripsi perubahan yang jelas.

---

**DapurDana — Kelola Dapur, Bangun Masa Depan Finansial.**
