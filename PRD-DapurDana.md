# Product Requirements Document (PRD) — DapurDana

> **Tagline:** Kelola Dapur, Bangun Masa Depan Finansial.
> **Konsep:** Digital Bookkeeping & SME Credit Profile
> **Platform:** Web Application
> **Versi Dokumen:** 2.0 (lengkap per navigasi, per tabel database)
> **Status:** Rancangan produk
> **Tanggal:** 19 Desember 2026
> **Catatan penamaan:** Draf awal navigasi memakai nama "CaterFinance". Dokumen ini memakai nama resmi **DapurDana** untuk semua role.

---

## Daftar Isi

1. [Ringkasan Produk](#1-ringkasan-produk)
2. [Latar Belakang dan Tujuan](#2-latar-belakang-dan-tujuan)
3. [Role, Hak Akses, dan Matriks RBAC](#3-role-hak-akses-dan-matriks-rbac)
4. [Peta Navigasi dan Ringkasan Tabel per Menu](#4-peta-navigasi-dan-ringkasan-tabel-per-menu)
5. [Spesifikasi Detail per Navigasi](#5-spesifikasi-detail-per-navigasi)
   - [A. Owner](#a-owner-pemilik-katering)
   - [B. Admin Keuangan](#b-admin-keuangan)
   - [C. Kreditur](#c-kreditur-lembaga-pembiayaan)
   - [D. Halaman Publik dan Autentikasi](#d-halaman-publik-dan-autentikasi)
6. [Modul AI](#6-modul-ai)
7. [Alur Bisnis Utama](#7-alur-bisnis-utama)
8. [Rancangan Database](#8-rancangan-database)
9. [Matriks Navigasi × Tabel (CRUD)](#9-matriks-navigasi--tabel-crud)
10. [Aturan Perhitungan dan Definisi Data](#10-aturan-perhitungan-dan-definisi-data)
11. [Arsitektur dan Teknologi](#11-arsitektur-dan-teknologi)
12. [UI/UX dan Identitas Brand](#12-uiux-dan-identitas-brand)
13. [Non-Functional Requirements](#13-non-functional-requirements)
14. [Prioritas MVP](#14-prioritas-mvp)
15. [Acceptance Criteria](#15-acceptance-criteria)
16. [Roadmap](#16-roadmap)
17. [Struktur Repository](#17-struktur-repository)
18. [Risiko dan Mitigasi](#18-risiko-dan-mitigasi)
19. [Batasan Produk](#19-batasan-produk)
20. [Definition of Done](#20-definition-of-done)

---

## 1. Ringkasan Produk

**DapurDana** adalah platform pembukuan digital dan pengelolaan keuangan untuk UMKM katering. Platform ini menghubungkan aktivitas operasional dapur (pesanan, pembayaran, pemasukan, pengeluaran, bukti transaksi) dengan pencatatan keuangan yang terstruktur.

Data pembukuan dirangkum menjadi laporan keuangan dan **Digital Credit Profile** sebagai dokumen pendukung pengajuan pembiayaan. Tiga modul AI melayani tiga role: membantu Owner memahami bisnis, membantu Admin Keuangan memeriksa pembukuan, dan membantu Kreditur melakukan analisis awal.

DapurDana **bukan bank atau lembaga pemberi pinjaman**. Keputusan pembiayaan tetap menjadi kewenangan lembaga pembiayaan.

## 2. Latar Belakang dan Tujuan

### Masalah

- Pemasukan dan pengeluaran dicatat manual (buku tulis, nota, spreadsheet) sehingga tidak konsisten.
- Pemilik sulit mengetahui kondisi kas dan keuntungan.
- Bukti pembayaran tersebar dan sulit ditelusuri.
- Pesanan tidak terhubung dengan pembayaran yang diterima.
- Laporan keuangan memakan waktu dan sering tidak tersedia.
- Rekam jejak keuangan belum tersusun untuk pengajuan pembiayaan.
- Kreditur membutuhkan informasi terstruktur untuk meninjau pengajuan.

### Problem Statement

UMKM katering membutuhkan sistem sederhana yang menghubungkan operasional usaha dengan pembukuan digital dan membentuk rekam jejak keuangan yang dapat ditinjau kreditur melalui proses yang aman dan berdasarkan persetujuan pemilik usaha.

### Tujuan Produk

1. Mendigitalisasi pencatatan pemasukan dan pengeluaran.
2. Menghubungkan pesanan katering dengan pembayaran yang diterima.
3. Menyediakan ringkasan keuangan dan laporan usaha.
4. Memberi Owner insight untuk pengembangan bisnis.
5. Membantu Admin Keuangan mengelola transaksi dan bukti.
6. Menyediakan Digital Credit Profile untuk pengajuan pembiayaan.
7. Membantu Kreditur meninjau pemohon secara terstruktur.
8. Menjaga privasi, keamanan, dan keterlacakan perubahan data.

### Indikator Keberhasilan (usulan)

| Indikator | Target awal |
|---|---|
| Transaksi yang memiliki bukti terlampir | ≥ 70% |
| Pesanan yang pembayarannya terhubung ke transaksi | 100% |
| Waktu menyusun laporan bulanan | < 2 menit |
| Pengajuan lengkap pada pengiriman pertama | ≥ 80% |
| Saran AI yang ditinjau Admin (diterima/diubah/ditolak) | 100% tercatat |

---

## 3. Role, Hak Akses, dan Matriks RBAC

| Role | Kode (`users.role`) | Pengguna | Tanggung jawab |
|---|---|---|---|
| Owner | `owner` | Pemilik usaha katering | Memantau bisnis, keuangan, laporan; mengajukan pembiayaan |
| Admin Keuangan | `admin` | Staf pembukuan usaha | Mencatat transaksi, mengelola pesanan, bukti, laporan |
| Kreditur | `kreditur` | Petugas lembaga pembiayaan | Memeriksa pemohon, menganalisis, memutuskan pengajuan |

### Aturan hak akses

- Owner hanya mengakses usaha miliknya (`businesses.owner_id = user.id`).
- Admin hanya mengakses usaha yang ditugaskan (`business_staff` berstatus `aktif`).
- Kreditur hanya mengakses pengajuan yang ditujukan ke lembaganya (`institution_staff`) **dan** yang sudah disetujui Owner lewat `financing_consents`.
- Kreditur tidak dapat mengubah data transaksi sumber.
- Setiap endpoint wajib memeriksa: autentikasi → role → kepemilikan/penugasan data.
- Perubahan transaksi dan keputusan pembiayaan wajib masuk `activity_logs`.

### Matriks hak akses per fitur

| Fitur | Owner | Admin | Kreditur |
|---|:-:|:-:|:-:|
| Lihat dashboard usaha | ✔ | ✔ | ✘ |
| Ubah profil usaha | ✔ | ✘ | ✘ |
| Tambah/koreksi transaksi | ✘ | ✔ | ✘ |
| Lihat transaksi | ✔ (baca) | ✔ | ✘ (hanya agregat/laporan yang dibagikan) |
| Kelola pesanan & pembayaran | ✘ | ✔ | ✘ |
| Unggah/hapus bukti transaksi | ✘ | ✔ | ✘ |
| Lihat bukti transaksi | ✔ | ✔ | ✔ (hanya jika dibagikan di consent) |
| Buat laporan keuangan | ✔ (lihat/unduh) | ✔ (susun/ekspor) | ✘ |
| Lihat laporan yang dibagikan | ✘ | ✘ | ✔ |
| Ajukan pembiayaan | ✔ | ✘ | ✘ |
| Ubah status & putuskan pengajuan | ✘ | ✘ | ✔ |
| AI Business Assistant | ✔ | ✘ | ✘ |
| AI Financial Analyzer | ✘ | ✔ | ✘ |
| AI Credit Risk Analyzer | ✘ | ✘ | ✔ |
| Kelola penugasan Admin ke usaha | ✔ | ✘ | ✘ |
| Kelola petugas lembaga | ✘ | ✘ | ✔ (peran pengelola lembaga) |

---

## 4. Peta Navigasi dan Ringkasan Tabel per Menu

Legenda: **R** = baca, **W** = tulis (insert/update), **D** = hapus/nonaktifkan.

### 4.1 Owner — `/owner`

| # | Menu | URL | Tabel yang dipakai |
|---|---|---|---|
| A.1 | Dashboard | `/owner` | R: `transactions`, `orders`, `payments`, `categories`, `financing_applications`, `ai_insights`, `notifications` |
| A.2 | Profil Usaha | `/owner/profil-usaha` | R/W: `businesses`, `business_staff`; R: `users`; W: `activity_logs` |
| A.3 | Keuangan | `/owner/keuangan` | R: `transactions`, `categories`, `payments`, `orders`, `transaction_proofs` |
| A.4 | Laporan Keuangan | `/owner/laporan` | R/W: `financial_reports`; R: `transactions`, `categories`, `businesses` |
| A.5 | Pengajuan Pembiayaan | `/owner/pembiayaan` | R/W: `financing_applications`, `financing_documents`, `financing_consents`; R: `financing_institutions`, `financing_document_requests`, `financing_decisions`, `financial_reports`; W: `notifications`, `activity_logs` |
| A.6 | AI Business Assistant | `/owner/ai-assistant` | R: `transactions`, `categories`, `orders`; R/W: `ai_insights` |
| A.7 | Notifikasi | `/owner/notifikasi` | R/W: `notifications` |
| A.8 | Pengaturan | `/owner/pengaturan` | R/W: `users`; R: `activity_logs` |

### 4.2 Admin Keuangan — `/admin`

| # | Menu | URL | Tabel yang dipakai |
|---|---|---|---|
| B.1 | Dashboard | `/admin` | R: `transactions`, `orders`, `payments`, `ai_transaction_suggestions`, `activity_logs`, `business_staff` |
| B.2 | Pemasukan | `/admin/pemasukan` | R/W/D: `transactions`; R: `categories`, `orders`; W: `payments`, `activity_logs`; R/W: `ai_transaction_suggestions` |
| B.3 | Pengeluaran | `/admin/pengeluaran` | R/W/D: `transactions`; R: `categories`; W: `activity_logs`; R/W: `ai_transaction_suggestions` |
| B.4 | Data Pesanan | `/admin/pesanan` | R/W/D: `orders`, `payments`; W: `transactions` (pemasukan dari pembayaran), `activity_logs` |
| B.5 | Bukti Transaksi | `/admin/bukti-transaksi` | R/W/D: `transaction_proofs`; R: `transactions`, `payments`; W: `activity_logs` |
| B.6 | Laporan Keuangan | `/admin/laporan` | R/W: `financial_reports`; R: `transactions`, `categories`, `transaction_proofs` |
| B.7 | AI Financial Analyzer | `/admin/ai-analyzer` | R: `transactions`, `transaction_proofs`, `categories`; R/W: `ai_transaction_suggestions`; W: `transactions` (setelah konfirmasi), `activity_logs` |
| B.8 | Notifikasi | `/admin/notifikasi` | R/W: `notifications` |
| B.9 | Pengaturan | `/admin/pengaturan` | R/W: `users`; R: `activity_logs` |

### 4.3 Kreditur — `/kreditur`

| # | Menu | URL | Tabel yang dipakai |
|---|---|---|---|
| C.1 | Dashboard | `/kreditur` | R: `financing_applications`, `financing_decisions`, `credit_analyses`, `institution_staff`, `notifications` |
| C.2 | Data Pemohon | `/kreditur/pemohon` | R: `financing_applications`, `financing_consents`, `businesses`, `users`, `financing_documents` |
| C.3 | Laporan Keuangan | `/kreditur/laporan` | R: `financial_reports`, `financing_consents`, `transactions` (agregat), `categories`, `transaction_proofs` (jika dibagikan); W: `activity_logs` |
| C.4 | Pengajuan Pembiayaan | `/kreditur/pengajuan` | R/W: `financing_applications`, `financing_document_requests`; R: `financing_documents`, `businesses`; W: `notifications`, `activity_logs` |
| C.5 | AI Credit Risk Analyzer | `/kreditur/ai-risk-analyzer` | R: `transactions`, `categories`, `financial_reports`, `financing_consents`; R/W: `credit_analyses`; W: `activity_logs` |
| C.6 | Verifikasi & Keputusan | `/kreditur/verifikasi` | R/W: `financing_applications`, `financing_decisions`, `credit_analyses` (manual), `financing_documents` (status verifikasi), `financing_document_requests`; W: `notifications`, `activity_logs` |
| C.7 | Riwayat Pembiayaan | `/kreditur/riwayat` | R: `financing_decisions`, `financing_applications`, `businesses`, `credit_analyses` |
| C.8 | Notifikasi | `/kreditur/notifikasi` | R/W: `notifications` |
| C.9 | Pengaturan | `/kreditur/pengaturan` | R/W: `users`, `financing_institutions`, `institution_staff`; R: `activity_logs` |

### 4.4 Publik dan Autentikasi

| Halaman | URL | Tabel |
|---|---|---|
| Landing Page | `/` | — |
| Login | `/login` | R/W: `users`; W: `activity_logs` |
| Register | `/register` | W: `users`, `businesses` (Owner), `activity_logs` |
| Tentang, Kontak, Kebijakan Privasi, Syarat & Ketentuan | `/tentang`, `/kontak`, `/kebijakan-privasi`, `/syarat-ketentuan` | — |

---

## 5. Spesifikasi Detail per Navigasi

Setiap menu memuat: tujuan, URL dan endpoint rancangan, fitur, tabel beserta kolom yang dipakai, aturan bisnis, dan kriteria selesai. Endpoint adalah rancangan dan dapat disesuaikan dengan routing aplikasi.

---

## A. Owner (Pemilik Katering)

### A.1 Dashboard

**Tujuan:** ringkasan kondisi bisnis dan keuangan dalam satu layar.

| Endpoint | Fungsi |
|---|---|
| `GET /owner` | Halaman dashboard |
| `GET /owner/api/ringkasan?periode=` | Data kartu ringkasan |
| `GET /owner/api/grafik?periode=` | Data grafik pemasukan vs pengeluaran |

**Fitur**

- Kartu: total pemasukan, total pengeluaran, saldo/selisih kas, laba rugi.
- Grafik pemasukan dan pengeluaran per hari/minggu/bulan (Chart.js).
- Jumlah pesanan per status dan status pembayaran.
- Status pengajuan pembiayaan terbaru.
- Insight terbaru AI Business Assistant.
- 10 transaksi terbaru dan badge notifikasi belum dibaca.
- Filter periode: harian, mingguan, bulanan, tahunan, rentang tanggal.

**Tabel dan kolom**

| Tabel | Akses | Kolom utama |
|---|---|---|
| `transactions` | R | `business_id`, `type`, `amount`, `transaction_date`, `category_id`, `status` |
| `categories` | R | `id`, `name`, `type` |
| `orders` | R | `status`, `payment_status`, `total_value`, `order_date` |
| `payments` | R | `amount`, `paid_at`, `order_id` |
| `financing_applications` | R | `application_number`, `status`, `amount_requested`, `institution_id` |
| `ai_insights` | R | `content`, `period_start`, `period_end`, `created_at` (1 terbaru, `module='business_assistant'`) |
| `notifications` | R | `is_read` (hitung belum dibaca) |

**Aturan:** hanya transaksi `status='aktif'` yang dihitung; nilai pesanan tidak dihitung sebagai pemasukan (lihat [10.1](#101-rumus-keuangan)).

**Selesai bila:** angka dashboard sama dengan hasil agregasi `transactions` pada periode yang sama dan tidak menampilkan data usaha lain.

---

### A.2 Profil Usaha

**Tujuan:** mengelola identitas usaha yang menjadi dasar Digital Credit Profile.

| Endpoint | Fungsi |
|---|---|
| `GET /owner/profil-usaha` | Lihat profil |
| `POST /owner/profil-usaha` | Simpan perubahan |
| `POST /owner/profil-usaha/logo` | Unggah logo |
| `POST /owner/profil-usaha/staff` | Tugaskan Admin Keuangan (by email) |
| `POST /owner/profil-usaha/staff/{id}/nonaktif` | Cabut penugasan |

**Fitur**

- Ubah nama usaha, jenis usaha, alamat, kota, provinsi, kontak, email usaha, tahun mulai, deskripsi, logo.
- Isi **saldo awal** dan tanggal saldo awal (dasar perhitungan arus kas).
- Indikator kelengkapan profil (persen).
- Kelola Admin Keuangan yang ditugaskan.

**Tabel dan kolom**

| Tabel | Akses | Kolom utama |
|---|---|---|
| `businesses` | R/W | `name`, `business_type`, `address`, `city`, `province`, `phone`, `email`, `established_year`, `description`, `logo_path`, `opening_balance`, `opening_balance_date` |
| `business_staff` | R/W | `business_id`, `user_id`, `status`, `assigned_by`, `assigned_at` |
| `users` | R | `name`, `email` (untuk daftar staf) |
| `activity_logs` | W | `action='business.update'`, `old_values`, `new_values` |

**Aturan**

- Hanya Owner pemilik yang dapat mengubah.
- Logo divalidasi (JPG/PNG/WEBP, maks 2 MB).
- Perubahan saldo awal setelah ada transaksi wajib dicatat di audit log dan memunculkan peringatan.
- Penugasan hanya untuk akun ber-role `admin`.

---

### A.3 Keuangan

**Tujuan:** Owner memantau pemasukan, pengeluaran, dan saldo kas (hanya baca).

| Endpoint | Fungsi |
|---|---|
| `GET /owner/keuangan` | Daftar transaksi + ringkasan |
| `GET /owner/keuangan/{id}` | Detail transaksi dan riwayat |
| `GET /owner/keuangan/{id}/bukti/{proofId}` | Unduh/lihat bukti (dengan cek akses) |

**Fitur**

- Tab Semua / Pemasukan / Pengeluaran.
- Filter: periode, kategori, jenis, metode pembayaran, pencarian keterangan.
- Kartu saldo awal, total masuk, total keluar, saldo akhir.
- Detail transaksi: terkait pesanan/pembayaran, bukti, riwayat koreksi.
- Ekspor daftar ke CSV (opsional).

**Tabel dan kolom**

| Tabel | Akses | Kolom utama |
|---|---|---|
| `transactions` | R | semua kolom bisnis, `status`, `void_reason` |
| `categories` | R | `name`, `type` |
| `orders` | R | `order_number`, `customer_name` (tautan dari transaksi) |
| `payments` | R | `payment_type`, `reference_no` |
| `transaction_proofs` | R | `file_name`, `mime_type`, `file_path` (disajikan lewat handler terproteksi) |
| `activity_logs` | R | riwayat koreksi per `entity_type='transaction'` |

**Aturan:** Owner tidak dapat menambah, mengubah, atau menghapus transaksi. Transaksi `dibatalkan` ditampilkan dengan penanda dan tidak masuk total.

---

### A.4 Laporan Keuangan

**Tujuan:** melihat dan mengunduh laporan usaha.

| Endpoint | Fungsi |
|---|---|
| `GET /owner/laporan` | Daftar dan pembuatan laporan |
| `POST /owner/laporan/generate` | Buat laporan (jenis + periode) |
| `GET /owner/laporan/{id}` | Tampilan laporan |
| `GET /owner/laporan/{id}/pdf` | Unduh PDF |

**Jenis laporan:** pemasukan, pengeluaran, laba rugi, arus kas, ringkasan harian, ringkasan bulanan.

**Fitur**

- Pilih jenis dan periode, lalu tampilkan atau unduh PDF.
- Setiap laporan menampilkan periode, waktu pembuatan, pembuat, sumber data, dan catatan basis kas.
- Riwayat laporan yang pernah dibuat.
- Penanda kelengkapan data (misal: jumlah transaksi tanpa bukti).

**Tabel dan kolom**

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financial_reports` | R/W | `report_type`, `period_start`, `period_end`, `generated_by`, `generated_at`, `total_income`, `total_expense`, `net_amount`, `data_snapshot`, `file_path` |
| `transactions` | R | agregasi per periode dan kategori |
| `categories` | R | pengelompokan |
| `businesses` | R | kop laporan, saldo awal |

**Aturan**

- Laporan menyimpan **snapshot** angka sehingga tidak berubah diam-diam bila transaksi dikoreksi kemudian; laporan baru dibuat untuk data terbaru.
- Laporan dapat ditelusuri ke transaksi sumber lewat filter periode yang sama.
- Pembuatan laporan dicatat di `activity_logs`.

---

### A.5 Pengajuan Pembiayaan

**Tujuan:** mengajukan pinjaman modal dan memantau statusnya.

| Endpoint | Fungsi |
|---|---|
| `GET /owner/pembiayaan` | Daftar pengajuan |
| `GET /owner/pembiayaan/baru` | Form pengajuan (wizard) |
| `POST /owner/pembiayaan` | Simpan draft |
| `POST /owner/pembiayaan/{id}/dokumen` | Unggah dokumen |
| `POST /owner/pembiayaan/{id}/consent` | Simpan persetujuan berbagi data |
| `POST /owner/pembiayaan/{id}/kirim` | Kirim pengajuan |
| `POST /owner/pembiayaan/{id}/batal` | Batalkan |
| `GET /owner/pembiayaan/{id}` | Detail, status, catatan, riwayat |
| `POST /owner/pembiayaan/{id}/consent/cabut` | Cabut persetujuan (sebelum keputusan) |

**Wizard pengajuan**

1. Pilih lembaga pembiayaan (`financing_institutions` aktif).
2. Isi jumlah, tujuan, dan jangka waktu (dalam batas lembaga).
3. Pilih laporan keuangan yang dibagikan dan periode data.
4. Lengkapi dokumen persyaratan.
5. Setujui pembagian data (profil, laporan, bukti, hasil AI) dengan penjelasan yang jelas.
6. Tinjau dan kirim.

**Status:** `draft`, `diajukan`, `menunggu_pemeriksaan`, `memerlukan_dokumen_tambahan`, `sedang_dianalisis`, `disetujui`, `ditolak`, `dibatalkan`.

**Tabel dan kolom**

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_institutions` | R | `name`, `min_amount`, `max_amount`, `min_tenor_months`, `max_tenor_months`, `is_active` |
| `financing_applications` | R/W | `application_number`, `business_id`, `institution_id`, `requested_by`, `amount_requested`, `purpose`, `tenor_months`, `status`, `submitted_at`, `report_period_start`, `report_period_end` |
| `financing_documents` | R/W | `application_id`, `document_type`, `file_path`, `file_name`, `verification_status` |
| `financing_consents` | R/W | `application_id`, `granted_by`, `share_profile`, `share_reports`, `share_proofs`, `share_ai_analysis`, `granted_at`, `revoked_at`, `consent_version` |
| `financing_document_requests` | R | permintaan dokumen tambahan dari kreditur; Owner memenuhinya lewat unggahan |
| `financing_decisions` | R | `decision`, `reason`, `decided_at` (setelah diputuskan) |
| `financial_reports` | R | laporan yang dipilih untuk dibagikan |
| `notifications` | W | ke Kreditur saat pengajuan dikirim |
| `activity_logs` | W | `application.submit`, `application.cancel`, `consent.grant/revoke` |

**Aturan**

- Pengajuan tidak dapat dikirim tanpa consent aktif dan dokumen wajib lengkap.
- Hanya satu pengajuan aktif per usaha per lembaga pada satu waktu.
- Setelah dikirim, data pengajuan tidak dapat diubah; hanya dokumen tambahan yang diminta.
- Pembatalan hanya sebelum status `disetujui` atau `ditolak`.
- Pencabutan consent menutup akses Kreditur ke data yang belum diunduh dan dicatat; Kreditur diberi notifikasi.
- Nomor pengajuan: `DD-YYYYMM-0001` (unik).

---

### A.6 AI Business Assistant

**Tujuan:** insight dan saran pengembangan usaha berdasarkan data tercatat.

| Endpoint | Fungsi |
|---|---|
| `GET /owner/ai-assistant` | Halaman + riwayat insight |
| `POST /owner/ai-assistant/analisis` | Minta analisis untuk periode tertentu |
| `GET /owner/ai-assistant/{id}` | Detail insight |

**Fitur**

- Tren pemasukan dan pengeluaran dibanding periode sebelumnya.
- Kenaikan biaya per kategori (misal bahan baku +15%).
- Kategori biaya terbesar dan proporsinya.
- Ringkasan performa dan pola pesanan (hari ramai, paket terlaris).
- Saran pengelolaan biaya.

**Tabel dan kolom**

| Tabel | Akses | Kolom utama |
|---|---|---|
| `transactions`, `categories`, `orders` | R | diagregasi dan dikirim ke AI Service sebagai ringkasan (bukan file bukti) |
| `ai_insights` | R/W | `business_id`, `user_id`, `module='business_assistant'`, `insight_type`, `period_start`, `period_end`, `input_summary`, `content`, `limitations`, `model_version`, `created_at` |

**Aturan**

- Setiap insight menampilkan periode, dasar data, dan keterbatasan; bila data < 1 bulan, AI menyatakan data belum cukup.
- Pembukuan tetap berjalan jika AI Service gagal (tampilkan pesan, tanpa mengganggu menu lain).
- AI tidak memberi jaminan peningkatan keuntungan.

---

### A.7 Notifikasi (Owner)

| Endpoint | Fungsi |
|---|---|
| `GET /owner/notifikasi` | Daftar (filter: semua/belum dibaca/jenis) |
| `POST /owner/notifikasi/{id}/baca` | Tandai dibaca |
| `POST /owner/notifikasi/baca-semua` | Tandai semua dibaca |

**Jenis:** transaksi baru/koreksi, pesanan dan pembayaran, laporan, pengajuan (dikirim, dokumen diminta, status berubah, keputusan), keamanan akun.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `notifications` | R/W | `user_id`, `type`, `title`, `message`, `link_url`, `related_type`, `related_id`, `is_read`, `read_at`, `created_at` |

**Aturan:** pengguna hanya melihat notifikasinya sendiri; preferensi jenis notifikasi mengikuti `users.notification_prefs`.

---

### A.8 Pengaturan (Owner)

| Endpoint | Fungsi |
|---|---|
| `GET /owner/pengaturan` | Halaman pengaturan |
| `POST /owner/pengaturan/profil` | Ubah nama, telepon, foto |
| `POST /owner/pengaturan/email` | Minta ubah email (verifikasi) |
| `POST /owner/pengaturan/password` | Ganti password |
| `POST /owner/pengaturan/notifikasi` | Preferensi notifikasi |
| `GET /owner/pengaturan/aktivitas` | Aktivitas login dan akun |
| `POST /logout` | Keluar |

| Tabel | Akses | Kolom utama |
|---|---|---|
| `users` | R/W | `name`, `phone`, `email`, `password_hash`, `avatar_path`, `notification_prefs`, `email_verified_at` |
| `activity_logs` | R | aktivitas akun sendiri (`login`, `password.change`) |

**Aturan:** ganti password memerlukan password lama; password di-hash (bcrypt/argon2); ganti password mengakhiri sesi lain.

---

## B. Admin Keuangan

> Admin dapat menangani lebih dari satu usaha. Setelah login, Admin memilih usaha aktif dari daftar `business_staff` (disimpan di session). Semua query wajib memakai `business_id` usaha aktif.

### B.1 Dashboard

| Endpoint | Fungsi |
|---|---|
| `GET /admin` | Dashboard |
| `POST /admin/pilih-usaha` | Ganti usaha aktif |

**Fitur:** total pemasukan/pengeluaran, saldo kas, jumlah transaksi, jumlah pesanan, pembayaran diterima vs belum, transaksi terbaru, aktivitas pembukuan terakhir, ringkasan saran AI yang menunggu tinjauan, pengingat (transaksi tanpa bukti, pesanan belum lunas mendekati tanggal penyajian).

| Tabel | Akses | Kolom utama |
|---|---|---|
| `business_staff`, `businesses` | R | daftar usaha ditugaskan |
| `transactions` | R | agregasi, `created_at` |
| `orders`, `payments` | R | status dan sisa tagihan |
| `ai_transaction_suggestions` | R | jumlah `status='menunggu'` |
| `activity_logs` | R | aktivitas terbaru usaha |

---

### B.2 Pemasukan

| Endpoint | Fungsi |
|---|---|
| `GET /admin/pemasukan` | Daftar + filter |
| `GET /admin/pemasukan/baru` | Form tambah |
| `POST /admin/pemasukan` | Simpan |
| `GET /admin/pemasukan/{id}` | Detail |
| `POST /admin/pemasukan/{id}/koreksi` | Koreksi (alasan wajib) |
| `POST /admin/pemasukan/{id}/batal` | Batalkan (void, alasan wajib) |

**Field form:** tanggal, sumber pemasukan (`counterparty`), kategori, nominal, metode pembayaran (tunai, transfer, QRIS, e-wallet, lainnya), keterangan, pesanan terkait (opsional), bukti (opsional).

| Tabel | Akses | Kolom utama |
|---|---|---|
| `transactions` | R/W | `business_id`, `type='pemasukan'`, `category_id`, `transaction_date`, `amount`, `payment_method`, `counterparty`, `description`, `order_id`, `payment_id`, `status`, `idempotency_key`, `created_by`, `updated_by`, `void_reason` |
| `categories` | R | kategori `type='pemasukan'` |
| `orders` | R | untuk menautkan pembayaran pesanan |
| `payments` | W | bila pemasukan menautkan pembayaran pesanan |
| `transaction_proofs` | W | bila unggah bukti langsung dari form |
| `ai_transaction_suggestions` | R/W | saran kategori/duplikat saat simpan |
| `activity_logs` | W | `transaction.create/update/void` |

**Aturan**

- Nominal > 0, tipe `DECIMAL(15,2)`; tanggal tidak boleh di masa depan (kecuali diizinkan konfigurasi).
- Token `idempotency_key` mencegah transaksi ganda saat form dikirim ulang.
- Transaksi tidak dihapus permanen; dibatalkan dengan alasan (status `dibatalkan`) dan jejak audit.
- Pemasukan dari pembayaran pesanan sebaiknya dibuat lewat menu Data Pesanan agar tidak ganda; form ini menolak menautkan pembayaran yang sudah punya transaksi.
- Koreksi menyimpan `old_values` dan `new_values`.

---

### B.3 Pengeluaran

| Endpoint | Fungsi |
|---|---|
| `GET /admin/pengeluaran` | Daftar + filter |
| `GET /admin/pengeluaran/baru` | Form tambah |
| `POST /admin/pengeluaran` | Simpan |
| `GET /admin/pengeluaran/{id}` | Detail |
| `POST /admin/pengeluaran/{id}/koreksi` | Koreksi |
| `POST /admin/pengeluaran/{id}/batal` | Batalkan |

**Field form:** tanggal, kategori, pemasok/penerima (opsional), nominal, metode pembayaran, keterangan, pesanan terkait (opsional, untuk biaya per pesanan), bukti.

**Kategori awal:** bahan baku, kemasan, transportasi, gas, listrik/air, tenaga kerja, peralatan, sewa, pemasaran, lainnya.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `transactions` | R/W | `type='pengeluaran'` + kolom seperti B.2 |
| `categories` | R | kategori `type='pengeluaran'` |
| `transaction_proofs` | W | unggah nota |
| `ai_transaction_suggestions` | R/W | saran kategori, duplikat, nominal tidak biasa |
| `activity_logs` | W | audit |

**Aturan:** sama dengan B.2; pengeluaran bernilai besar (ambang dapat dikonfigurasi) tanpa bukti ditandai pengingat, tidak diblokir.

---

### B.4 Data Pesanan

| Endpoint | Fungsi |
|---|---|
| `GET /admin/pesanan` | Daftar + filter status |
| `POST /admin/pesanan` | Tambah pesanan |
| `GET /admin/pesanan/{id}` | Detail + riwayat pembayaran |
| `POST /admin/pesanan/{id}/ubah` | Ubah data pesanan |
| `POST /admin/pesanan/{id}/status` | Ubah status pesanan |
| `POST /admin/pesanan/{id}/pembayaran` | Catat pembayaran diterima |
| `POST /admin/pesanan/{id}/batal` | Batalkan pesanan |

**Field:** nomor pesanan (otomatis), nama dan kontak pelanggan, tanggal pesanan, tanggal penyajian, jenis paket, jumlah porsi, nilai pesanan, catatan.

**Status pesanan:** `baru`, `diproses`, `selesai`, `dibatalkan`.
**Status pembayaran:** `belum_dibayar`, `uang_muka`, `dibayar_sebagian`, `lunas`, `dikembalikan` (dihitung dari total `payments`).

| Tabel | Akses | Kolom utama |
|---|---|---|
| `orders` | R/W | `order_number`, `customer_name`, `customer_phone`, `order_date`, `event_date`, `package_name`, `quantity`, `total_value`, `status`, `payment_status`, `notes`, `deleted_at` |
| `payments` | R/W | `order_id`, `payment_type`, `amount`, `paid_at`, `method`, `reference_no`, `received_by` (tautan ke transaksi lewat `transactions.payment_id`) |
| `transactions` | W | satu pemasukan otomatis per pembayaran (`payment_id`); refund menjadi pengeluaran |
| `transaction_proofs` | R/W | bukti per pembayaran |
| `activity_logs` | W | audit |

**Aturan penting (anti hitung ganda)**

- Nilai pesanan **bukan** pemasukan. Pemasukan hanya lahir dari pembayaran yang benar-benar diterima.
- Pencatatan pembayaran dan pembuatan transaksi pemasukan berjalan dalam **satu transaksi database**; jika salah satu gagal, keduanya dibatalkan.
- Total pembayaran tidak boleh melebihi nilai pesanan kecuali ada konfirmasi eksplisit (kelebihan bayar ditandai).
- `payment_status` dihitung ulang setiap pembayaran ditambah, dikoreksi, atau di-void.
- Pembatalan pesanan yang sudah ada pembayaran memerlukan keputusan: refund (membuat pengeluaran) atau pembayaran ditahan (tercatat di catatan).

---

### B.5 Bukti Transaksi

| Endpoint | Fungsi |
|---|---|
| `GET /admin/bukti-transaksi` | Galeri/daftar bukti + filter (belum terhubung, per periode) |
| `POST /admin/bukti-transaksi/upload` | Unggah (multi-file) |
| `POST /admin/bukti-transaksi/{id}/hubungkan` | Hubungkan ke transaksi/pembayaran |
| `GET /admin/bukti-transaksi/{id}/file` | Sajikan file (cek akses) |
| `POST /admin/bukti-transaksi/{id}/hapus` | Hapus lunak |

**Jenis bukti:** nota, struk, bukti transfer, invoice, foto lain.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `transaction_proofs` | R/W/D | `business_id`, `transaction_id`, `payment_id`, `file_name`, `file_path`, `mime_type`, `file_size`, `checksum_sha256`, `proof_type`, `uploaded_by`, `deleted_at` |
| `transactions`, `payments` | R | daftar tujuan penautan |
| `activity_logs` | W | `proof.upload/link/delete` |

**Aturan**

- Tipe diizinkan: JPG, PNG, WEBP, PDF; ukuran maks 5 MB per file (konfigurasi).
- Nama file disimpan acak di `uploads/`, nama asli di kolom `file_name`; validasi dilakukan pada isi file (MIME sniffing), bukan hanya ekstensi.
- `uploads/` tidak disajikan sebagai direktori statis; semua file lewat handler yang memeriksa login, role, dan kepemilikan.
- `checksum_sha256` dipakai mendeteksi file duplikat.
- Penghapusan bersifat lunak; bukti yang sudah dibagikan dalam pengajuan aktif tidak boleh dihapus.

---

### B.6 Laporan Keuangan (Admin)

| Endpoint | Fungsi |
|---|---|
| `GET /admin/laporan` | Daftar laporan |
| `POST /admin/laporan/generate` | Susun laporan |
| `GET /admin/laporan/{id}` | Tampilan |
| `GET /admin/laporan/{id}/pdf` | Ekspor PDF |
| `GET /admin/laporan/pemeriksaan?periode=` | Pemeriksaan kelengkapan |

**Fitur:** laporan pemasukan, pengeluaran, transaksi harian/bulanan, laba rugi, arus kas; pilih periode; pemeriksaan kelengkapan (transaksi tanpa kategori/bukti, pembayaran belum tertaut, tanggal kosong); ekspor PDF.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financial_reports` | R/W | seperti A.4 |
| `transactions`, `categories` | R | sumber agregasi |
| `transaction_proofs` | R | hitung kelengkapan bukti |
| `activity_logs` | W | `report.generate` |

**Aturan:** sama dengan A.4; tambahan, laporan dengan temuan ketidaklengkapan tetap dapat dibuat tetapi memuat ringkasan catatan data.

---

### B.7 AI Financial Analyzer

| Endpoint | Fungsi |
|---|---|
| `GET /admin/ai-analyzer` | Daftar saran menunggu tinjauan + ringkasan |
| `POST /admin/ai-analyzer/analisis` | Jalankan analisis periode/batch |
| `POST /admin/ai-analyzer/saran/{id}/terima` | Terima saran |
| `POST /admin/ai-analyzer/saran/{id}/ubah` | Terima dengan perubahan |
| `POST /admin/ai-analyzer/saran/{id}/tolak` | Tolak |
| `POST /admin/ai-analyzer/ocr/{proofId}` | Ekstraksi nota (P1, opsional) |

**Jenis saran:** kategori, kemungkinan duplikat, nominal/pola tidak biasa, data tidak lengkap, hasil OCR, ringkasan transaksi.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `ai_transaction_suggestions` | R/W | `business_id`, `transaction_id`, `proof_id`, `suggestion_type`, `suggested_value` (JSON), `message`, `confidence`, `status` (`menunggu`/`diterima`/`diubah`/`ditolak`), `reviewed_by`, `reviewed_at` |
| `transactions` | R, W (hanya setelah konfirmasi) | `category_id`, dan lainnya sesuai saran yang dikonfirmasi |
| `transaction_proofs` | R | sumber OCR |
| `categories` | R | daftar kategori valid |
| `activity_logs` | W | `ai.suggestion.accept/modify/reject` + perubahan transaksi |

**Aturan**

- AI **tidak** mengubah transaksi otomatis. Perubahan hanya terjadi saat Admin menekan terima/ubah, dan dicatat siapa, kapan, dan nilai lama-baru.
- Setiap saran menampilkan alasan singkat dan tingkat keyakinan.
- Saran yang ditolak disimpan untuk evaluasi akurasi.
- Kegagalan AI Service tidak menghalangi pencatatan transaksi.

---

### B.8 Notifikasi (Admin)

Endpoint dan tabel sama dengan A.7 (`/admin/notifikasi`).
**Jenis:** pesanan baru, pembayaran diterima, bukti diunggah/belum tertaut, koreksi/pembatalan transaksi, laporan siap, saran AI menunggu, penugasan usaha baru.

### B.9 Pengaturan (Admin)

Endpoint dan tabel sama dengan A.8 (`/admin/pengaturan`). Tambahan: daftar usaha yang ditugaskan (R: `business_staff`) dan pilihan usaha default.

---

## C. Kreditur (Lembaga Pembiayaan)

> Kreditur terhubung ke satu lembaga lewat `institution_staff`. Semua data pemohon hanya tampil bila pengajuan ditujukan ke lembaga tersebut dan consent Owner masih aktif.

### C.1 Dashboard

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur` | Dashboard |

**Fitur:** jumlah pengajuan masuk, menunggu pemeriksaan, sedang dianalisis, memerlukan dokumen tambahan, disetujui, ditolak; total nominal diajukan; pengajuan terbaru; tugas yang ditugaskan ke saya; pengajuan yang menunggu terlalu lama (SLA).

| Tabel | Akses | Kolom utama |
|---|---|---|
| `institution_staff` | R | lembaga petugas |
| `financing_applications` | R | `status`, `amount_requested`, `submitted_at`, `assigned_to` |
| `financing_decisions` | R | hitung keputusan |
| `credit_analyses` | R | status analisis |
| `notifications` | R | badge |

---

### C.2 Data Pemohon

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/pemohon` | Daftar pemohon dari pengajuan lembaga |
| `GET /kreditur/pemohon/{applicationId}` | Profil pemohon dan usaha |

**Fitur:** nama pemilik, nama usaha, jenis dan alamat usaha, lama usaha (dihitung dari `established_year`), kontak (sesuai consent), kelengkapan profil, dokumen pendukung dengan status verifikasi.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_applications` | R | penghubung pemohon |
| `financing_consents` | R | `share_profile`, `revoked_at` (gerbang akses) |
| `businesses` | R | profil usaha sesuai consent |
| `users` | R | nama Owner (field terbatas: tanpa `password_hash`) |
| `financing_documents` | R | dokumen pemohon |

**Aturan:** field kontak pribadi disembunyikan bila `share_profile` tidak mencakupnya; setiap pembukaan profil dicatat di `activity_logs` (`applicant.view`).

---

### C.3 Laporan Keuangan (Kreditur)

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/laporan/{applicationId}` | Laporan yang dibagikan untuk pengajuan |
| `GET /kreditur/laporan/{applicationId}/pdf` | Unduh (bila diizinkan) |
| `GET /kreditur/laporan/{applicationId}/transaksi` | Tabel transaksi periode yang dibagikan (read-only) |

**Fitur:** pemasukan dan pengeluaran per periode, laba rugi, arus kas, rata-rata pemasukan bulanan, grafik tren, pola transaksi, kelengkapan dan periode data, persentase transaksi dengan bukti.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_consents` | R | `share_reports`, `share_proofs`, `revoked_at` |
| `financial_reports` | R | hanya laporan yang dipilih di pengajuan |
| `transactions` | R | dibatasi periode `report_period_start/end` dan hanya jika dibagikan |
| `categories` | R | label |
| `transaction_proofs` | R | hanya jika `share_proofs = 1` |
| `activity_logs` | W | `report.view`, `report.download` |

**Aturan:** Kreditur hanya membaca. Periode di luar yang disetujui Owner tidak dapat dibuka. Pengunduhan tergantung izin dan kebijakan lembaga.

---

### C.4 Pengajuan Pembiayaan (Kreditur)

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/pengajuan` | Daftar + filter status/tanggal/nominal |
| `GET /kreditur/pengajuan/{id}` | Detail |
| `POST /kreditur/pengajuan/{id}/ambil` | Ambil/tugaskan ke petugas |
| `POST /kreditur/pengajuan/{id}/status` | Ubah status (sesuai transisi yang valid) |
| `POST /kreditur/pengajuan/{id}/minta-dokumen` | Minta dokumen tambahan |

**Fitur:** daftar dan detail (jumlah, tujuan, tenor, dokumen, tanggal, status), penugasan petugas, permintaan dokumen tambahan dengan batas waktu, catatan internal.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_applications` | R/W | `status`, `assigned_to`, `updated_at` |
| `financing_documents` | R | dokumen pengajuan |
| `financing_document_requests` | R/W | `application_id`, `requested_by`, `document_name`, `note`, `due_date`, `status` |
| `businesses` | R | ringkasan usaha |
| `notifications` | W | ke Owner saat status/permintaan berubah |
| `activity_logs` | W | `application.status_change`, `document.request` |

**Transisi status yang valid**

```text
draft → diajukan → menunggu_pemeriksaan → sedang_dianalisis → disetujui | ditolak
                         ↓                       ↓
              memerlukan_dokumen_tambahan ←──────┘  (kembali ke menunggu_pemeriksaan setelah dokumen dipenuhi)
draft/diajukan/menunggu_pemeriksaan/memerlukan_dokumen_tambahan → dibatalkan (oleh Owner)
```

Status `disetujui` dan `ditolak` hanya dapat ditetapkan lewat menu C.6 (menyimpan keputusan), bukan lewat dropdown status.

---

### C.5 AI Credit Risk Analyzer

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/ai-risk-analyzer/{applicationId}` | Hasil analisis terakhir + riwayat |
| `POST /kreditur/ai-risk-analyzer/{applicationId}/analisis` | Jalankan analisis |
| `POST /kreditur/ai-risk-analyzer/{applicationId}/simulasi` | Simulasi kemampuan bayar (asumsi bunga/tenor diisi Kreditur) |

**Indikator** (rumus di [10.2](#102-indikator-analisis-kredit)): rata-rata pemasukan bulanan, variasi pemasukan, rasio pengeluaran/pemasukan, rata-rata arus kas bersih, jumlah bulan data, persentase transaksi dengan bukti, konsentrasi pelanggan, tren 3 bulan, DSCR simulasi.

**Keluaran wajib:** periode data, indikator yang dipakai, faktor pendukung, hal yang perlu diperiksa, keterbatasan data, waktu analisis, versi model.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_consents` | R | `share_ai_analysis`, `share_reports`, `revoked_at` (gerbang) |
| `transactions`, `categories` | R | data periode yang dibagikan |
| `financial_reports` | R | laporan dibagikan |
| `credit_analyses` | R/W | `application_id`, `analysis_type='ai'`, `period_start`, `period_end`, `indicators` (JSON), `supporting_factors`, `review_points`, `data_limitations`, `summary`, `model_version`, `status`, `created_at` |
| `activity_logs` | W | `ai.credit_analysis.run` |

**Aturan**

- AI **tidak** menyetujui atau menolak pembiayaan, tidak menghasilkan skor yang tampil sebagai keputusan, dan tidak mengubah status pengajuan.
- Data yang tidak tersedia ditandai "tidak tersedia", bukan dianggap buruk.
- Kreditur dapat membuka transaksi sumber untuk setiap indikator.
- Jika `share_ai_analysis = 0`, analisis hanya memakai data yang diizinkan dan tidak menyimpan salinan data lain.

---

### C.6 Verifikasi & Keputusan

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/verifikasi/{applicationId}` | Halaman pemeriksaan |
| `POST /kreditur/verifikasi/{id}/dokumen/{docId}` | Tandai dokumen: sesuai / tidak sesuai / perlu ulang |
| `POST /kreditur/verifikasi/{id}/catatan` | Simpan catatan/checklist pemeriksaan manual |
| `POST /kreditur/verifikasi/{id}/keputusan` | Setujui atau tolak |

**Fitur:** checklist identitas dan dokumen, tinjau laporan dan hasil AI berdampingan, minta dokumen tambahan, catatan pemeriksaan, keputusan **disetujui** (opsional jumlah dan tenor disetujui) atau **ditolak** (alasan wajib).

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_applications` | R/W | `status` → `disetujui`/`ditolak` |
| `financing_documents` | R/W | `verification_status`, `verified_by`, `verified_at` |
| `credit_analyses` | R/W | catatan manual (`analysis_type='manual'`, `verification_checklist`, `summary`) |
| `financing_decisions` | W | `application_id`, `decided_by`, `decision`, `approved_amount`, `approved_tenor_months`, `reason`, `notes`, `decided_at` |
| `financing_document_requests` | R/W | status permintaan |
| `notifications` | W | ke Owner |
| `activity_logs` | W | `decision.approve/reject` |

**Aturan**

- Keputusan hanya dapat dibuat oleh petugas yang terhubung ke lembaga tujuan, dan hanya satu keputusan final per pengajuan (`UNIQUE(application_id)` pada keputusan final).
- Alasan wajib diisi untuk penolakan dan disarankan untuk persetujuan.
- Konfirmasi dua langkah sebelum keputusan disimpan; keputusan final tidak dapat diubah (koreksi hanya lewat keputusan susulan beralasan yang tercatat).
- Hasil AI ditampilkan sebagai referensi dengan label "bantuan analisis, bukan keputusan".

---

### C.7 Riwayat Pembiayaan

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/riwayat` | Daftar keputusan + filter |
| `GET /kreditur/riwayat/{id}` | Detail keputusan |
| `GET /kreditur/riwayat/ekspor` | Ekspor CSV (opsional) |

**Kolom:** nomor pengajuan, pemohon, usaha, jumlah diajukan/disetujui, tanggal pengajuan, tanggal keputusan, status akhir, petugas, catatan.

| Tabel | Akses | Kolom utama |
|---|---|---|
| `financing_decisions` | R | `decision`, `approved_amount`, `reason`, `decided_by`, `decided_at` |
| `financing_applications` | R | nomor, nominal, status |
| `businesses` | R | nama usaha |
| `credit_analyses` | R | rujukan analisis yang dipakai |

**Aturan:** akses ke detail data pemohon pada riwayat mengikuti consent; setelah consent dicabut atau melewati masa retensi, hanya metadata keputusan yang tampil.

---

### C.8 Notifikasi (Kreditur)

Endpoint dan tabel sama dengan A.7 (`/kreditur/notifikasi`).
**Jenis:** pengajuan baru, dokumen tambahan diunggah, consent dicabut, hasil analisis selesai, pengajuan ditugaskan, tenggat permintaan dokumen.

### C.9 Pengaturan (Kreditur)

| Endpoint | Fungsi |
|---|---|
| `GET /kreditur/pengaturan` | Halaman |
| `POST /kreditur/pengaturan/akun` | Profil, password, notifikasi (sama A.8) |
| `POST /kreditur/pengaturan/lembaga` | Profil lembaga (pengelola) |
| `POST /kreditur/pengaturan/petugas` | Tambah/nonaktifkan petugas (pengelola) |

| Tabel | Akses | Kolom utama |
|---|---|---|
| `users` | R/W | akun sendiri |
| `financing_institutions` | R/W (pengelola) | `name`, `institution_type`, `description`, `contact_email`, `contact_phone`, `address`, `min_amount`, `max_amount`, `min_tenor_months`, `max_tenor_months`, `required_documents` (JSON), `is_active`, `logo_path` |
| `institution_staff` | R/W (pengelola) | `institution_id`, `user_id`, `position`, `is_manager`, `status` |
| `activity_logs` | R/W | audit perubahan lembaga |

---

## D. Halaman Publik dan Autentikasi

| Halaman | URL | Keterangan |
|---|---|---|
| Landing Page | `/` | Penjelasan produk, CTA daftar/login |
| Login | `/login` | Email + password; redirect sesuai role (`/owner`, `/admin`, `/kreditur`) |
| Register | `/register` | Pendaftaran Owner (membuat `users` dan `businesses` awal); akun Admin diundang oleh Owner; akun Kreditur dibuat/disetujui lewat lembaga |
| Lupa password | `/lupa-password`, `/reset-password` | Token sekali pakai berbatas waktu |
| Tentang, Kontak, Kebijakan Privasi, Syarat & Ketentuan | `/tentang`, `/kontak`, `/kebijakan-privasi`, `/syarat-ketentuan` | Konten statis |

| Tabel | Akses | Keterangan |
|---|---|---|
| `users` | R/W | `email`, `password_hash`, `role`, `status`, `failed_login_count`, `locked_until`, `last_login_at` |
| `businesses` | W | dibuat saat registrasi Owner |
| `activity_logs` | W | `login.success`, `login.failed`, `logout`, `register` |

**Aturan:** pembatasan percobaan login (rate limiting + kunci sementara), session cookie `HttpOnly`/`Secure`/`SameSite`, token CSRF pada setiap form POST, pesan error login tidak membocorkan apakah email terdaftar.

---

## 6. Modul AI

| Role | Modul | Tujuan | Tabel keluaran |
|---|---|---|---|
| Owner | AI Business Assistant | Insight dan saran pengembangan usaha | `ai_insights` |
| Admin Keuangan | AI Financial Analyzer | Otomatisasi dan pemeriksaan pembukuan | `ai_transaction_suggestions` |
| Kreditur | AI Credit Risk Analyzer | Analisis awal risiko dan kemampuan membayar | `credit_analyses` |

### Prinsip AI

1. Data transaksi tersimpan adalah sumber kebenaran utama.
2. AI tidak mengubah transaksi tanpa konfirmasi pihak berwenang.
3. Hasil menyebutkan periode dan dasar data.
4. AI menyatakan bila data tidak cukup.
5. Hasil dapat diperiksa manusia dan ditelusuri ke data sumber.
6. Data diproses sesuai tujuan dan izin (consent).
7. AI Credit Risk Analyzer bukan penentu keputusan kredit.
8. Kegagalan AI tidak menghentikan pembukuan inti.

### Contoh keluaran

| Modul | Contoh |
|---|---|
| Business Assistant | "Pengeluaran bahan baku bulan ini meningkat 15% dibanding bulan lalu. Pertimbangkan evaluasi pemasok untuk mengoptimalkan biaya." |
| Financial Analyzer | "Transaksi Rp500.000 terdeteksi sebagai kemungkinan pembelian bahan baku. Periksa dan konfirmasi kategorinya." |
| Credit Risk Analyzer | "Berdasarkan riwayat transaksi, ditemukan pola arus kas yang perlu diperiksa lebih lanjut sebelum keputusan pembiayaan." |

### Kontrak API AI Service (rancangan, FastAPI)

| Endpoint | Pemanggil | Input | Output |
|---|---|---|---|
| `POST /v1/business-insight` | Backend Go (Owner) | Ringkasan agregat usaha + periode | `insight`, `basis`, `limitations` |
| `POST /v1/transaction-review` | Backend Go (Admin) | Transaksi/batch + riwayat kategori | daftar saran + `confidence` |
| `POST /v1/ocr` (P1) | Backend Go (Admin) | File bukti | teks dan field terekstrak |
| `POST /v1/credit-analysis` | Backend Go (Kreditur) | Deret waktu transaksi yang dibagikan + asumsi | `indicators`, `supporting_factors`, `review_points`, `limitations` |

Backend Go yang menyaring data berdasarkan role dan consent **sebelum** mengirim ke AI Service; AI Service tidak mengakses database langsung dan mengautentikasi lewat service token. Tahap awal berbasis statistik dan aturan bisnis; machine learning atau LLM ditambahkan setelah data dan evaluasi memadai.

| Teknologi | Kegunaan |
|---|---|
| Python + FastAPI | Layanan analisis |
| Pandas | Pengolahan deret waktu transaksi |
| Scikit-learn | Klasifikasi kategori, deteksi anomali (jika data cukup) |
| OCR (opsional) | Ekstraksi nota |
| LLM (opsional) | Penjelasan insight dalam bahasa sederhana |

---

## 7. Alur Bisnis Utama

### 7.1 Pembukuan

1. Admin login dan memilih usaha yang ditugaskan.
2. Admin mencatat pemasukan/pengeluaran (atau pembayaran pesanan).
3. Admin mengunggah bukti.
4. AI Financial Analyzer memberi saran/peringatan (`ai_transaction_suggestions`).
5. Admin memeriksa dan mengonfirmasi.
6. Sistem menyimpan transaksi dan `activity_logs`.
7. Dashboard dan laporan diperbarui; Owner menerima notifikasi bila relevan.

### 7.2 Pesanan → Pembayaran → Pemasukan

1. Admin membuat pesanan (`orders`), status pembayaran `belum_dibayar`.
2. Pelanggan membayar uang muka → Admin mencatat `payments` (`uang_muka`).
3. Sistem membuat satu `transactions` pemasukan bertaut `payment_id` (satu transaksi DB).
4. `orders.payment_status` dihitung ulang.
5. Pelunasan dicatat sama; status menjadi `lunas`.
6. Refund (bila ada) membuat `payments` bertipe `refund` dan transaksi pengeluaran.

### 7.3 Pengajuan Pembiayaan

1. Owner melengkapi profil dan memiliki laporan.
2. Owner memilih lembaga, mengisi jumlah, tujuan, tenor.
3. Owner mengunggah dokumen dan memberi consent.
4. Owner mengirim → status `diajukan` → notifikasi ke Kreditur.
5. Kreditur mengambil pengajuan → `menunggu_pemeriksaan`.
6. Kreditur memeriksa profil/dokumen/laporan; bila kurang, meminta dokumen (`memerlukan_dokumen_tambahan`).
7. Kreditur menjalankan AI Credit Risk Analyzer → `sedang_dianalisis`.
8. Kreditur memeriksa data sumber dan menyimpan keputusan (`financing_decisions`).
9. Status berubah `disetujui`/`ditolak`; Owner diberi notifikasi.

### 7.4 AI Business Assistant

Owner membuka modul → backend mengagregasi data sesuai izin → AI Service menganalisis → insight disimpan di `ai_insights` dan ditampilkan dengan periode, dasar, dan keterbatasan.

### 7.5 AI Financial Analyzer

Admin memasukkan transaksi/bukti → validasi → AI memberi saran → Admin terima/ubah/tolak → hasil final dan jejak perubahan tersimpan.

### 7.6 AI Credit Risk Analyzer

Kreditur membuka pengajuan → sistem memeriksa consent dan kelengkapan → AI menghitung indikator → hasil dan keterbatasan ditampilkan → Kreditur memeriksa sumber → Kreditur memutuskan sendiri → analisis dan keputusan tercatat.

---

## 8. Rancangan Database

**DBMS:** MySQL 8, engine InnoDB, charset `utf8mb4`. Nominal uang `DECIMAL(15,2)`. Semua tabel memiliki `created_at`/`updated_at`.

### 8.1 Daftar Tabel

17 tabel inti dari rancangan awal + 5 tabel tambahan yang diusulkan agar kebutuhan consent, kewenangan kreditur, saran AI, dan reset password terpenuhi (ditandai ⊕).

| # | Tabel | Fungsi |
|---|---|---|
| 1 | `users` | Akun dan role pengguna |
| 2 | `businesses` | Profil usaha |
| 3 | `business_staff` | Penugasan Admin Keuangan ke usaha |
| 4 | `categories` | Kategori transaksi |
| 5 | `transactions` | Pemasukan dan pengeluaran |
| 6 | `orders` | Pesanan katering |
| 7 | `payments` | Pembayaran pesanan |
| 8 | `transaction_proofs` | Bukti transaksi |
| 9 | `financial_reports` | Metadata dan snapshot laporan |
| 10 | `financing_institutions` | Lembaga pembiayaan |
| 11 | `financing_applications` | Pengajuan pembiayaan |
| 12 | `financing_documents` | Dokumen pengajuan |
| 13 | `credit_analyses` | Hasil analisis AI dan pemeriksaan manual |
| 14 | `financing_decisions` | Keputusan kreditur |
| 15 | `notifications` | Notifikasi |
| 16 | `activity_logs` | Audit aktivitas |
| 17 | `ai_insights` | Riwayat insight AI Business Assistant |
| 18 ⊕ | `institution_staff` | Penghubung Kreditur ke lembaga |
| 19 ⊕ | `financing_consents` | Persetujuan Owner membagikan data |
| 20 ⊕ | `financing_document_requests` | Permintaan dokumen tambahan |
| 21 ⊕ | `ai_transaction_suggestions` | Saran AI Financial Analyzer + hasil tinjauan Admin |
| 22 ⊕ | `password_resets` | Token reset password |

### 8.2 Relasi (ERD)

```mermaid
erDiagram
    users ||--o{ businesses : "owner_id"
    businesses ||--o{ business_staff : ""
    users ||--o{ business_staff : "admin"
    businesses ||--o{ transactions : ""
    businesses ||--o{ orders : ""
    businesses ||--o{ categories : "custom (nullable)"
    categories ||--o{ transactions : ""
    orders ||--o{ payments : ""
    payments ||--o| transactions : "payment_id"
    orders ||--o{ transactions : "order_id"
    transactions ||--o{ transaction_proofs : ""
    payments ||--o{ transaction_proofs : ""
    transactions ||--o{ ai_transaction_suggestions : ""
    businesses ||--o{ financial_reports : ""
    businesses ||--o{ ai_insights : ""
    businesses ||--o{ financing_applications : ""
    financing_institutions ||--o{ financing_applications : ""
    financing_institutions ||--o{ institution_staff : ""
    users ||--o{ institution_staff : "kreditur"
    financing_applications ||--o{ financing_documents : ""
    financing_applications ||--o{ financing_document_requests : ""
    financing_applications ||--o{ financing_consents : ""
    financing_applications ||--o{ credit_analyses : ""
    financing_applications ||--o| financing_decisions : ""
    users ||--o{ notifications : ""
    users ||--o{ activity_logs : ""
```

### 8.3 Skema SQL (MySQL 8)

```sql
-- ============ AKUN ============
CREATE TABLE users (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name               VARCHAR(120) NOT NULL,
  email              VARCHAR(191) NOT NULL,
  phone              VARCHAR(30) NULL,
  password_hash      VARCHAR(255) NOT NULL,
  role               ENUM('owner','admin','kreditur') NOT NULL,
  status             ENUM('menunggu_verifikasi','aktif','nonaktif') NOT NULL DEFAULT 'menunggu_verifikasi',
  avatar_path        VARCHAR(255) NULL,
  notification_prefs JSON NULL,
  email_verified_at  DATETIME NULL,
  failed_login_count INT UNSIGNED NOT NULL DEFAULT 0,
  locked_until       DATETIME NULL,
  last_login_at      DATETIME NULL,
  created_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_users_email (email),
  KEY idx_users_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE password_resets (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id     BIGINT UNSIGNED NOT NULL,
  token_hash  CHAR(64) NOT NULL,
  expires_at  DATETIME NOT NULL,
  used_at     DATETIME NULL,
  created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_pr_token (token_hash),
  CONSTRAINT fk_pr_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB;

-- ============ USAHA ============
CREATE TABLE businesses (
  id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  owner_id              BIGINT UNSIGNED NOT NULL,
  name                  VARCHAR(150) NOT NULL,
  business_type         VARCHAR(80) NOT NULL DEFAULT 'Katering',
  address               TEXT NULL,
  city                  VARCHAR(80) NULL,
  province              VARCHAR(80) NULL,
  phone                 VARCHAR(30) NULL,
  email                 VARCHAR(191) NULL,
  established_year      SMALLINT UNSIGNED NULL,
  description           TEXT NULL,
  logo_path             VARCHAR(255) NULL,
  opening_balance       DECIMAL(15,2) NOT NULL DEFAULT 0,
  opening_balance_date  DATE NULL,
  status                ENUM('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  KEY idx_biz_owner (owner_id),
  CONSTRAINT fk_biz_owner FOREIGN KEY (owner_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE business_staff (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id  BIGINT UNSIGNED NOT NULL,
  user_id      BIGINT UNSIGNED NOT NULL,
  status       ENUM('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  assigned_by  BIGINT UNSIGNED NOT NULL,
  assigned_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_staff (business_id, user_id),
  CONSTRAINT fk_bs_biz  FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_bs_user FOREIGN KEY (user_id) REFERENCES users(id),
  CONSTRAINT fk_bs_by   FOREIGN KEY (assigned_by) REFERENCES users(id)
) ENGINE=InnoDB;

-- ============ KATEGORI ============
CREATE TABLE categories (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id  BIGINT UNSIGNED NULL,           -- NULL = kategori bawaan sistem
  name         VARCHAR(80) NOT NULL,
  type         ENUM('pemasukan','pengeluaran') NOT NULL,
  is_default   TINYINT(1) NOT NULL DEFAULT 0,
  is_active    TINYINT(1) NOT NULL DEFAULT 1,
  UNIQUE KEY uq_cat (business_id, name, type),
  CONSTRAINT fk_cat_biz FOREIGN KEY (business_id) REFERENCES businesses(id)
) ENGINE=InnoDB;

-- ============ PESANAN & PEMBAYARAN ============
CREATE TABLE orders (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id    BIGINT UNSIGNED NOT NULL,
  order_number   VARCHAR(30) NOT NULL,
  customer_name  VARCHAR(120) NOT NULL,
  customer_phone VARCHAR(30) NULL,
  order_date     DATE NOT NULL,
  event_date     DATE NULL,
  package_name   VARCHAR(120) NULL,
  quantity       INT UNSIGNED NOT NULL DEFAULT 1,
  total_value    DECIMAL(15,2) NOT NULL,
  status         ENUM('baru','diproses','selesai','dibatalkan') NOT NULL DEFAULT 'baru',
  payment_status ENUM('belum_dibayar','uang_muka','dibayar_sebagian','lunas','dikembalikan') NOT NULL DEFAULT 'belum_dibayar',
  notes          TEXT NULL,
  created_by     BIGINT UNSIGNED NOT NULL,
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at     DATETIME NULL,
  UNIQUE KEY uq_order_no (business_id, order_number),
  KEY idx_orders_date (business_id, order_date),
  CONSTRAINT fk_ord_biz  FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_ord_user FOREIGN KEY (created_by) REFERENCES users(id),
  CONSTRAINT ck_ord_val CHECK (total_value >= 0)
) ENGINE=InnoDB;

CREATE TABLE payments (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  order_id     BIGINT UNSIGNED NOT NULL,
  payment_type ENUM('uang_muka','cicilan','pelunasan','refund') NOT NULL,
  amount       DECIMAL(15,2) NOT NULL,
  paid_at      DATETIME NOT NULL,
  method       ENUM('tunai','transfer','qris','ewallet','lainnya') NOT NULL,
  reference_no VARCHAR(80) NULL,
  notes        VARCHAR(255) NULL,
  status       ENUM('aktif','dibatalkan') NOT NULL DEFAULT 'aktif',
  received_by  BIGINT UNSIGNED NOT NULL,
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_pay_order (order_id),
  CONSTRAINT fk_pay_order FOREIGN KEY (order_id) REFERENCES orders(id),
  CONSTRAINT fk_pay_user  FOREIGN KEY (received_by) REFERENCES users(id),
  CONSTRAINT ck_pay_amt CHECK (amount > 0)
) ENGINE=InnoDB;

-- ============ TRANSAKSI ============
CREATE TABLE transactions (
  id               BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id      BIGINT UNSIGNED NOT NULL,
  type             ENUM('pemasukan','pengeluaran') NOT NULL,
  category_id      BIGINT UNSIGNED NULL,
  transaction_date DATE NOT NULL,
  amount           DECIMAL(15,2) NOT NULL,
  payment_method   ENUM('tunai','transfer','qris','ewallet','lainnya') NOT NULL DEFAULT 'tunai',
  counterparty     VARCHAR(150) NULL,           -- sumber pemasukan / pemasok
  description      VARCHAR(255) NULL,
  order_id         BIGINT UNSIGNED NULL,
  payment_id       BIGINT UNSIGNED NULL,        -- UNIQUE: satu pembayaran = satu transaksi
  status           ENUM('aktif','dibatalkan') NOT NULL DEFAULT 'aktif',
  void_reason      VARCHAR(255) NULL,
  voided_at        DATETIME NULL,
  idempotency_key  CHAR(36) NULL,
  created_by       BIGINT UNSIGNED NOT NULL,
  updated_by       BIGINT UNSIGNED NULL,
  created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_tx_payment (payment_id),
  UNIQUE KEY uq_tx_idem (business_id, idempotency_key),
  KEY idx_tx_period (business_id, transaction_date, type, status),
  KEY idx_tx_cat (business_id, category_id),
  CONSTRAINT fk_tx_biz   FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_tx_cat   FOREIGN KEY (category_id) REFERENCES categories(id),
  CONSTRAINT fk_tx_order FOREIGN KEY (order_id)    REFERENCES orders(id),
  CONSTRAINT fk_tx_pay   FOREIGN KEY (payment_id)  REFERENCES payments(id),
  CONSTRAINT fk_tx_cby   FOREIGN KEY (created_by)  REFERENCES users(id),
  CONSTRAINT ck_tx_amt CHECK (amount > 0)
) ENGINE=InnoDB;

CREATE TABLE transaction_proofs (
  id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id     BIGINT UNSIGNED NOT NULL,
  transaction_id  BIGINT UNSIGNED NULL,
  payment_id      BIGINT UNSIGNED NULL,
  proof_type      ENUM('nota','struk','bukti_transfer','invoice','lainnya') NOT NULL DEFAULT 'nota',
  file_name       VARCHAR(255) NOT NULL,        -- nama asli
  file_path       VARCHAR(255) NOT NULL,        -- nama acak di uploads/
  mime_type       VARCHAR(80) NOT NULL,
  file_size       INT UNSIGNED NOT NULL,
  checksum_sha256 CHAR(64) NOT NULL,
  ocr_text        MEDIUMTEXT NULL,
  uploaded_by     BIGINT UNSIGNED NOT NULL,
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at      DATETIME NULL,
  KEY idx_proof_tx (transaction_id),
  KEY idx_proof_sum (business_id, checksum_sha256),
  CONSTRAINT fk_pf_biz FOREIGN KEY (business_id)   REFERENCES businesses(id),
  CONSTRAINT fk_pf_tx  FOREIGN KEY (transaction_id) REFERENCES transactions(id),
  CONSTRAINT fk_pf_pay FOREIGN KEY (payment_id)     REFERENCES payments(id),
  CONSTRAINT fk_pf_usr FOREIGN KEY (uploaded_by)    REFERENCES users(id)
) ENGINE=InnoDB;

-- ============ LAPORAN ============
CREATE TABLE financial_reports (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id    BIGINT UNSIGNED NOT NULL,
  report_type    ENUM('pemasukan','pengeluaran','laba_rugi','arus_kas','harian','bulanan') NOT NULL,
  period_start   DATE NOT NULL,
  period_end     DATE NOT NULL,
  total_income   DECIMAL(15,2) NOT NULL DEFAULT 0,
  total_expense  DECIMAL(15,2) NOT NULL DEFAULT 0,
  net_amount     DECIMAL(15,2) NOT NULL DEFAULT 0,
  data_snapshot  JSON NOT NULL,                 -- angka & rincian saat dibuat
  completeness   JSON NULL,                     -- hasil pemeriksaan kelengkapan
  file_path      VARCHAR(255) NULL,             -- PDF
  generated_by   BIGINT UNSIGNED NOT NULL,
  generated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_rep (business_id, report_type, period_start, period_end),
  CONSTRAINT fk_rep_biz FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_rep_usr FOREIGN KEY (generated_by) REFERENCES users(id)
) ENGINE=InnoDB;

-- ============ PEMBIAYAAN ============
CREATE TABLE financing_institutions (
  id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name              VARCHAR(150) NOT NULL,
  institution_type  VARCHAR(60) NULL,           -- bank, koperasi, fintech, dll.
  description       TEXT NULL,
  contact_email     VARCHAR(191) NULL,
  contact_phone     VARCHAR(30) NULL,
  address           TEXT NULL,
  min_amount        DECIMAL(15,2) NULL,
  max_amount        DECIMAL(15,2) NULL,
  min_tenor_months  SMALLINT UNSIGNED NULL,
  max_tenor_months  SMALLINT UNSIGNED NULL,
  required_documents JSON NULL,
  logo_path         VARCHAR(255) NULL,
  is_active         TINYINT(1) NOT NULL DEFAULT 1,
  created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE institution_staff (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  institution_id BIGINT UNSIGNED NOT NULL,
  user_id       BIGINT UNSIGNED NOT NULL,
  position      VARCHAR(80) NULL,
  is_manager    TINYINT(1) NOT NULL DEFAULT 0,
  status        ENUM('aktif','nonaktif') NOT NULL DEFAULT 'aktif',
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_inst_staff (institution_id, user_id),
  CONSTRAINT fk_is_inst FOREIGN KEY (institution_id) REFERENCES financing_institutions(id),
  CONSTRAINT fk_is_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE financing_applications (
  id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_number  VARCHAR(30) NOT NULL,
  business_id         BIGINT UNSIGNED NOT NULL,
  institution_id      BIGINT UNSIGNED NOT NULL,
  requested_by        BIGINT UNSIGNED NOT NULL,
  assigned_to         BIGINT UNSIGNED NULL,     -- petugas kreditur
  amount_requested    DECIMAL(15,2) NOT NULL,
  purpose             VARCHAR(255) NOT NULL,
  tenor_months        SMALLINT UNSIGNED NOT NULL,
  report_period_start DATE NULL,
  report_period_end   DATE NULL,
  status ENUM('draft','diajukan','menunggu_pemeriksaan','memerlukan_dokumen_tambahan',
              'sedang_dianalisis','disetujui','ditolak','dibatalkan') NOT NULL DEFAULT 'draft',
  submitted_at        DATETIME NULL,
  closed_at           DATETIME NULL,
  created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_app_no (application_number),
  KEY idx_app_inst (institution_id, status),
  KEY idx_app_biz (business_id, status),
  CONSTRAINT fk_app_biz  FOREIGN KEY (business_id)    REFERENCES businesses(id),
  CONSTRAINT fk_app_inst FOREIGN KEY (institution_id) REFERENCES financing_institutions(id),
  CONSTRAINT fk_app_req  FOREIGN KEY (requested_by)   REFERENCES users(id),
  CONSTRAINT fk_app_asg  FOREIGN KEY (assigned_to)    REFERENCES users(id),
  CONSTRAINT ck_app_amt CHECK (amount_requested > 0)
) ENGINE=InnoDB;

CREATE TABLE financing_consents (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id     BIGINT UNSIGNED NOT NULL,
  granted_by         BIGINT UNSIGNED NOT NULL,
  share_profile      TINYINT(1) NOT NULL DEFAULT 1,
  share_reports      TINYINT(1) NOT NULL DEFAULT 1,
  share_proofs       TINYINT(1) NOT NULL DEFAULT 0,
  share_ai_analysis  TINYINT(1) NOT NULL DEFAULT 0,
  data_period_start  DATE NOT NULL,
  data_period_end    DATE NOT NULL,
  consent_version    VARCHAR(20) NOT NULL,
  ip_address         VARCHAR(45) NULL,
  granted_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  revoked_at         DATETIME NULL,
  KEY idx_cons_app (application_id),
  CONSTRAINT fk_cons_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_cons_usr FOREIGN KEY (granted_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE financing_document_requests (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id BIGINT UNSIGNED NOT NULL,
  requested_by   BIGINT UNSIGNED NOT NULL,
  document_name  VARCHAR(150) NOT NULL,
  note           VARCHAR(255) NULL,
  due_date       DATE NULL,
  status         ENUM('menunggu','dipenuhi','dibatalkan') NOT NULL DEFAULT 'menunggu',
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  fulfilled_at   DATETIME NULL,
  CONSTRAINT fk_dr_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_dr_usr FOREIGN KEY (requested_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE financing_documents (
  id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id      BIGINT UNSIGNED NOT NULL,
  request_id          BIGINT UNSIGNED NULL,
  document_type       ENUM('ktp','npwp','nib_izin_usaha','rekening_koran','foto_usaha','surat_pernyataan','lainnya') NOT NULL,
  file_name           VARCHAR(255) NOT NULL,
  file_path           VARCHAR(255) NOT NULL,
  mime_type           VARCHAR(80) NOT NULL,
  file_size           INT UNSIGNED NOT NULL,
  verification_status ENUM('belum_diperiksa','sesuai','tidak_sesuai','perlu_ulang') NOT NULL DEFAULT 'belum_diperiksa',
  verified_by         BIGINT UNSIGNED NULL,
  verified_at         DATETIME NULL,
  uploaded_by         BIGINT UNSIGNED NOT NULL,
  created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_fd_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_fd_req FOREIGN KEY (request_id) REFERENCES financing_document_requests(id),
  CONSTRAINT fk_fd_vby FOREIGN KEY (verified_by) REFERENCES users(id),
  CONSTRAINT fk_fd_upl FOREIGN KEY (uploaded_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE credit_analyses (
  id                     BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id         BIGINT UNSIGNED NOT NULL,
  analysis_type          ENUM('ai','manual') NOT NULL,
  analyzed_by            BIGINT UNSIGNED NULL,   -- pemicu (ai) atau pemeriksa (manual)
  period_start           DATE NULL,
  period_end             DATE NULL,
  indicators             JSON NULL,
  supporting_factors     JSON NULL,
  review_points          JSON NULL,
  data_limitations       TEXT NULL,
  verification_checklist JSON NULL,
  summary                TEXT NULL,
  model_version          VARCHAR(40) NULL,
  status                 ENUM('berjalan','selesai','gagal') NOT NULL DEFAULT 'selesai',
  created_at             DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_ca_app (application_id, analysis_type),
  CONSTRAINT fk_ca_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_ca_usr FOREIGN KEY (analyzed_by) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE financing_decisions (
  id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  application_id        BIGINT UNSIGNED NOT NULL,
  decided_by            BIGINT UNSIGNED NOT NULL,
  decision              ENUM('disetujui','ditolak') NOT NULL,
  approved_amount       DECIMAL(15,2) NULL,
  approved_tenor_months SMALLINT UNSIGNED NULL,
  reason                TEXT NOT NULL,
  notes                 TEXT NULL,
  ai_analysis_id        BIGINT UNSIGNED NULL,   -- rujukan analisis yang ditinjau (opsional)
  decided_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_dec_app (application_id),
  CONSTRAINT fk_dec_app FOREIGN KEY (application_id) REFERENCES financing_applications(id),
  CONSTRAINT fk_dec_usr FOREIGN KEY (decided_by) REFERENCES users(id),
  CONSTRAINT fk_dec_ai  FOREIGN KEY (ai_analysis_id) REFERENCES credit_analyses(id)
) ENGINE=InnoDB;

-- ============ AI ============
CREATE TABLE ai_insights (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id   BIGINT UNSIGNED NOT NULL,
  user_id       BIGINT UNSIGNED NOT NULL,
  module        ENUM('business_assistant') NOT NULL DEFAULT 'business_assistant',
  insight_type  ENUM('tren','biaya','performa','pesanan','saran') NOT NULL,
  period_start  DATE NOT NULL,
  period_end    DATE NOT NULL,
  input_summary JSON NULL,
  content       TEXT NOT NULL,
  limitations   TEXT NULL,
  model_version VARCHAR(40) NULL,
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_ai_biz (business_id, created_at),
  CONSTRAINT fk_ai_biz FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_ai_usr FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE ai_transaction_suggestions (
  id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  business_id     BIGINT UNSIGNED NOT NULL,
  transaction_id  BIGINT UNSIGNED NULL,
  proof_id        BIGINT UNSIGNED NULL,
  suggestion_type ENUM('kategori','duplikat','anomali','data_tidak_lengkap','ocr','ringkasan') NOT NULL,
  suggested_value JSON NULL,
  message         VARCHAR(500) NOT NULL,
  confidence      DECIMAL(4,3) NULL,
  status          ENUM('menunggu','diterima','diubah','ditolak') NOT NULL DEFAULT 'menunggu',
  reviewed_by     BIGINT UNSIGNED NULL,
  reviewed_at     DATETIME NULL,
  model_version   VARCHAR(40) NULL,
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_ats (business_id, status),
  CONSTRAINT fk_ats_biz FOREIGN KEY (business_id) REFERENCES businesses(id),
  CONSTRAINT fk_ats_tx  FOREIGN KEY (transaction_id) REFERENCES transactions(id),
  CONSTRAINT fk_ats_pf  FOREIGN KEY (proof_id) REFERENCES transaction_proofs(id),
  CONSTRAINT fk_ats_usr FOREIGN KEY (reviewed_by) REFERENCES users(id)
) ENGINE=InnoDB;

-- ============ NOTIFIKASI & AUDIT ============
CREATE TABLE notifications (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id       BIGINT UNSIGNED NOT NULL,
  type          VARCHAR(50) NOT NULL,
  title         VARCHAR(150) NOT NULL,
  message       VARCHAR(500) NOT NULL,
  link_url      VARCHAR(255) NULL,
  related_type  VARCHAR(50) NULL,
  related_id    BIGINT UNSIGNED NULL,
  is_read       TINYINT(1) NOT NULL DEFAULT 0,
  read_at       DATETIME NULL,
  created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_notif_user (user_id, is_read, created_at),
  CONSTRAINT fk_notif_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB;

CREATE TABLE activity_logs (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id      BIGINT UNSIGNED NULL,
  business_id  BIGINT UNSIGNED NULL,
  action       VARCHAR(60) NOT NULL,            -- mis. transaction.update
  entity_type  VARCHAR(50) NULL,
  entity_id    BIGINT UNSIGNED NULL,
  old_values   JSON NULL,
  new_values   JSON NULL,
  ip_address   VARCHAR(45) NULL,
  user_agent   VARCHAR(255) NULL,
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_log_entity (entity_type, entity_id),
  KEY idx_log_user (user_id, created_at),
  KEY idx_log_biz (business_id, created_at)
) ENGINE=InnoDB;
```

> Catatan: `activity_logs` bersifat *append-only* (tanpa update/delete oleh aplikasi). Data awal (seed) `categories` bawaan: pemasukan (Penjualan Katering, Uang Muka, Pelunasan, Pemasukan Lain) dan pengeluaran (Bahan Baku, Kemasan, Transportasi, Gas, Listrik/Air, Tenaga Kerja, Peralatan, Sewa, Pemasaran, Lainnya).

### 8.4 Aturan Data

- Setiap transaksi, pesanan, dan laporan terkait ke satu `business_id`.
- Query selalu memakai parameter dan klausa `business_id` dari session (bukan dari input pengguna).
- Satu pembayaran menghasilkan paling banyak satu transaksi (`uq_tx_payment`).
- Transaksi tidak dihapus; dibatalkan dengan alasan dan jejak audit.
- Laporan menyimpan snapshot dan dapat ditelusuri ke transaksi sumber lewat periode.
- Keputusan final satu per pengajuan (`uq_dec_app`).
- Akses Kreditur ke data pemohon hanya jika ada `financing_consents` dengan `revoked_at IS NULL` dan cakupan sesuai.
- Retensi: ditetapkan kebijakan terpisah (usulan: dokumen pengajuan yang ditolak/dibatalkan dihapus setelah masa retensi; `activity_logs` disimpan minimal 5 tahun).

---

## 9. Matriks Navigasi × Tabel (CRUD)

C = create, R = read, U = update, D = hapus/nonaktifkan. Kolom hanya memuat tabel yang diakses; `—` berarti tidak diakses.

| Tabel | A.1 | A.2 | A.3 | A.4 | A.5 | A.6 | A.7 | A.8 |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| `users` | — | R | — | — | — | — | — | RU |
| `businesses` | — | RU | — | R | — | — | — | — |
| `business_staff` | — | CRUD | — | — | — | — | — | — |
| `categories` | R | — | R | R | — | R | — | — |
| `transactions` | R | — | R | R | — | R | — | — |
| `orders` | R | — | R | — | — | R | — | — |
| `payments` | R | — | R | — | — | — | — | — |
| `transaction_proofs` | — | — | R | — | — | — | — | — |
| `financial_reports` | — | — | — | CR | R | — | — | — |
| `financing_institutions` | — | — | — | — | R | — | — | — |
| `financing_applications` | R | — | — | — | CRU | — | — | — |
| `financing_documents` | — | — | — | — | CRU | — | — | — |
| `financing_consents` | — | — | — | — | CRU | — | — | — |
| `financing_document_requests` | — | — | — | — | R | — | — | — |
| `financing_decisions` | — | — | — | — | R | — | — | — |
| `ai_insights` | R | — | — | — | — | CR | — | — |
| `notifications` | R | — | — | — | C | — | RU | — |
| `activity_logs` | — | C | — | C | C | — | — | R |

| Tabel | B.1 | B.2 | B.3 | B.4 | B.5 | B.6 | B.7 | B.8 | B.9 |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| `users` | — | — | — | — | — | — | — | — | RU |
| `businesses` | R | R | R | R | R | R | R | — | R |
| `business_staff` | R | R | R | R | R | R | R | — | R |
| `categories` | — | R | R | R | — | R | R | — | — |
| `transactions` | R | CRU | CRU | C | R | R | RU* | — | — |
| `orders` | R | R | R | CRUD | — | — | — | — | — |
| `payments` | R | C | — | CRU | R | — | — | — | — |
| `transaction_proofs` | — | C | C | CR | CRUD | R | R | — | — |
| `financial_reports` | — | — | — | — | — | CR | — | — | — |
| `ai_transaction_suggestions` | R | CRU | CRU | — | — | — | CRU | — | — |
| `notifications` | R | C | C | C | C | C | C | RU | — |
| `activity_logs` | R | C | C | C | C | C | C | — | R |

\*Hanya setelah konfirmasi Admin atas saran AI.

| Tabel | C.1 | C.2 | C.3 | C.4 | C.5 | C.6 | C.7 | C.8 | C.9 |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| `users` | — | R | — | — | — | — | — | — | RU |
| `businesses` | — | R | — | R | — | — | R | — | — |
| `categories` | — | — | R | — | R | — | — | — | — |
| `transactions` | — | — | R | — | R | — | — | — | — |
| `transaction_proofs` | — | — | R | — | — | — | — | — | — |
| `financial_reports` | — | — | R | — | R | — | — | — | — |
| `financing_institutions` | — | — | — | — | — | — | — | — | RU |
| `institution_staff` | R | — | — | — | — | — | — | — | CRUD |
| `financing_applications` | R | R | — | RU | R | RU | R | — | — |
| `financing_consents` | — | R | R | — | R | — | — | — | — |
| `financing_documents` | — | R | — | R | — | RU | — | — | — |
| `financing_document_requests` | — | — | — | CRU | — | CRU | — | — | — |
| `credit_analyses` | R | — | — | — | CR | CRU | R | — | — |
| `financing_decisions` | R | — | — | — | — | C | R | — | — |
| `notifications` | R | — | — | C | — | C | — | RU | — |
| `activity_logs` | — | C | C | C | C | C | — | — | CR |

---

## 10. Aturan Perhitungan dan Definisi Data

### 10.1 Rumus Keuangan

Basis: **kas (cash basis)**, hanya transaksi `status='aktif'`.

| Besaran | Rumus |
|---|---|
| Total pemasukan | `SUM(amount)` dengan `type='pemasukan'` pada periode |
| Total pengeluaran | `SUM(amount)` dengan `type='pengeluaran'` pada periode |
| Laba (rugi) | Total pemasukan − total pengeluaran |
| Saldo awal periode | `opening_balance` + (pemasukan − pengeluaran) sebelum `period_start` (sejak `opening_balance_date`) |
| Arus kas bersih | Total pemasukan − total pengeluaran |
| Saldo akhir | Saldo awal periode + arus kas bersih |
| Sisa tagihan pesanan | `total_value` − `SUM(payments.amount)` (non-refund, aktif) + refund |
| Status pembayaran | 0 → `belum_dibayar`; bayar pertama bertipe uang muka dan < nilai → `uang_muka`; antara → `dibayar_sebagian`; ≥ nilai → `lunas`; refund penuh → `dikembalikan` |

> Laporan laba rugi pada MVP bersifat sederhana berbasis kas (tanpa HPP, penyusutan, dan piutang). Label laporan menyebutkan basis ini agar tidak disalahartikan sebagai laporan akuntansi akrual.

### 10.2 Indikator Analisis Kredit

Dihitung per bulan kalender pada periode yang dibagikan.

| Indikator | Rumus / definisi |
|---|---|
| Rata-rata pemasukan bulanan | Rata-rata pemasukan per bulan |
| Variasi pemasukan | Koefisien variasi = simpangan baku ÷ rata-rata pemasukan bulanan |
| Rasio pengeluaran | Total pengeluaran ÷ total pemasukan |
| Arus kas bersih rata-rata | Rata-rata (pemasukan − pengeluaran) per bulan |
| Jumlah bulan aktif | Bulan yang memiliki ≥ 1 transaksi |
| Kelengkapan bukti | Transaksi bernilai di atas ambang yang punya bukti ÷ semua transaksi tersebut |
| Konsentrasi pelanggan | Porsi pemasukan dari 3 sumber terbesar |
| Tren 3 bulan | Selisih rata-rata pemasukan 3 bulan terakhir vs 3 bulan sebelumnya |
| DSCR simulasi | Arus kas bersih rata-rata ÷ angsuran bulanan simulasi; angsuran dihitung dari jumlah, tenor, dan bunga yang diisi Kreditur |

Hasil adalah indikator bantu. Indikator yang datanya tidak mencukupi (misal < 3 bulan) ditandai "data belum cukup".

### 10.3 Penomoran

| Objek | Format | Contoh |
|---|---|---|
| Nomor pesanan | `ORD-YYYYMM-0001` (unik per usaha) | `ORD-202612-0007` |
| Nomor pengajuan | `DD-YYYYMM-0001` (unik global) | `DD-202612-0001` |

---

## 11. Arsitektur dan Teknologi

| Komponen | Teknologi |
|---|---|
| Backend utama | Golang |
| Database | MySQL 8 |
| Frontend | HTML, CSS, JavaScript |
| Template | Go HTML Templates |
| Grafik | Chart.js (rencana) |
| PDF | Pustaka PDF Go atau render HTML→PDF (diputuskan saat implementasi) |
| AI Service | Python, FastAPI, Pandas, Scikit-learn |
| Komunikasi | REST API (Go ↔ AI Service, token layanan) |

```text
 Owner / Admin Keuangan / Kreditur
                |
        Web: HTML, CSS, JS
                |
          Golang Backend
   Auth • RBAC • Business Logic • Audit
        |        |         |
      owner/   admin/   kreditur/     (handler → repository)
        \        |        /
              MySQL  +  uploads/ (file terproteksi)
                |
       (agregat data yang diizinkan)
                |
        Python AI Service (opsional)
   Business • Financial • Credit Risk
```

Middleware Go: `RequireAuth` → `RequireRole(role)` → `RequireOwnership` (usaha/pengajuan) → handler. Setiap perubahan data memanggil `AuditLog`.

---

## 12. UI/UX dan Identitas Brand

- **Nama:** DapurDana. **Tagline:** Kelola Dapur, Bangun Masa Depan Finansial.
- **Gaya:** modern, profesional, sederhana, mudah dipakai UMKM.

| Warna | Hex | Penggunaan |
|---|---|---|
| Dark Navy | `#0B1220` | Background utama |
| Black | `#050505` | Elemen gelap |
| Electric Blue | `#1677FF` | Tombol dan aksen |
| White | `#FFFFFF` | Teks utama |
| Muted Gray | `#94A3B8` | Teks sekunder |

**Prinsip desain:** dark mode utama; sidebar navigasi sesuai role; kartu ringkasan keuangan; grafik mudah dibaca; form transaksi sederhana dan cepat; status pengajuan terlihat jelas (badge berwarna); responsive desktop/tablet/smartphone; Bahasa Indonesia sederhana; format Rupiah `Rp1.234.567` dan tanggal `DD MMM YYYY`; label "Saran AI" selalu terlihat berbeda dari data resmi.

---

## 13. Non-Functional Requirements

### Keamanan

- Password di-hash (bcrypt/argon2); kebijakan password minimal 8 karakter.
- Session cookie `HttpOnly`, `Secure`, `SameSite=Lax`; masa berlaku dan rotasi session.
- RBAC + pemeriksaan kepemilikan di setiap endpoint.
- Query berparameter (anti SQL injection); escape otomatis `html/template` (anti XSS).
- Token CSRF pada semua form POST.
- Rate limiting login dan kunci akun sementara.
- Upload divalidasi tipe (isi file) dan ukuran; nama file acak; `uploads/` tidak dapat diakses langsung.
- HTTPS pada deployment; kredensial lewat variabel lingkungan, bukan kode.
- Audit log untuk aktivitas penting.

### Privasi

- Owner mengetahui dan menyetujui data yang dibagikan; consent dapat dicabut.
- Kreditur hanya melihat data yang dibutuhkan dan diizinkan, akses dicatat.
- Kebijakan retensi dan penghapusan data ditetapkan dan dipublikasikan.

### Keandalan dan Kinerja

- Backup database berkala dan uji pemulihan.
- Kegagalan AI Service tidak menghentikan pembukuan inti (timeout, circuit breaker).
- Pencegahan transaksi ganda (idempotency key dan constraint unik).
- Operasi pembayaran + transaksi dalam satu transaksi database.
- Halaman daftar memakai pagination (default 20 baris); indeks pada kolom filter utama.
- Target: halaman utama < 2 detik pada data 10.000 transaksi/usaha; pembuatan laporan bulanan < 5 detik.
- Analisis berat dijalankan asynchronous (status `berjalan` → `selesai`/`gagal`).
- Error tidak membocorkan detail teknis.

---

## 14. Prioritas MVP

### P0 — Wajib

| Role | Cakupan |
|---|---|
| Owner | Login, dashboard, profil usaha, keuangan (baca), laporan, pengajuan pembiayaan + status |
| Admin | Login, dashboard, CRUD pemasukan/pengeluaran, pesanan + pembayaran, upload bukti, laporan |
| Kreditur | Login, dashboard, data pemohon, laporan dibagikan, pemeriksaan, ubah status, keputusan + alasan |
| Sistem | Multi-role auth, RBAC + kepemilikan, MySQL, audit log dasar, ekspor PDF, consent berbagi data, notifikasi dasar |

Tabel P0: `users`, `businesses`, `business_staff`, `categories`, `transactions`, `orders`, `payments`, `transaction_proofs`, `financial_reports`, `financing_institutions`, `institution_staff`, `financing_applications`, `financing_documents`, `financing_consents`, `financing_document_requests`, `financing_decisions`, `notifications`, `activity_logs`, `password_resets`.

### P1 — AI dan fitur lanjutan

AI Business Assistant, AI Financial Analyzer, AI Credit Risk Analyzer (`ai_insights`, `ai_transaction_suggestions`, `credit_analyses` bertipe `ai`), grafik lanjutan, OCR bukti, notifikasi lengkap, ekspor CSV, riwayat analisis.

### P2 — Jangka panjang

Prediksi arus kas, integrasi pembayaran, integrasi lembaga pembiayaan, sumber data eksternal dengan consent, analitik portofolio, PWA/mobile.

---

## 15. Acceptance Criteria

MVP memenuhi kebutuhan dasar apabila:

1. Ketiga role dapat login dan diarahkan ke dashboard yang sesuai.
2. Pengguna tidak dapat mengakses data di luar kewenangannya (diuji dengan mengganti ID di URL).
3. Admin dapat mencatat pemasukan dan pengeluaran; kirim form dua kali tidak membuat transaksi ganda.
4. Pembayaran pesanan membuat tepat satu transaksi pemasukan; nilai pesanan tidak masuk pemasukan.
5. Admin dapat mengunggah bukti yang hanya dapat diakses pengguna berwenang.
6. Dashboard dan laporan sesuai agregasi transaksi aktif.
7. Owner dapat mengajukan pembiayaan dengan consent dan melihat status.
8. Kreditur hanya melihat pengajuan lembaganya dan data yang di-consent.
9. Kreditur dapat meminta dokumen tambahan, menyimpan keputusan beserta alasan.
10. Owner menerima notifikasi perubahan status.
11. Koreksi transaksi, pembatalan, dan keputusan tercatat di `activity_logs` (siapa, kapan, nilai lama-baru).
12. Fitur utama dapat digunakan pada desktop dan smartphone.
13. AI (bila aktif) hanya memberi saran; tidak ada perubahan transaksi atau keputusan otomatis.
14. Pencabutan consent menutup akses Kreditur dan tercatat.

---

## 16. Roadmap

| Tahap | Fokus | Hasil |
|---|---|---|
| 1 | Analisis kebutuhan dan UI/UX | Alur dan rancangan layar |
| 2 | Database dan autentikasi | Skema 8.3, login multi-role, RBAC |
| 3 | Admin Keuangan | Transaksi, pesanan, pembayaran, bukti |
| 4 | Owner | Dashboard, keuangan, laporan, profil |
| 5 | Pembiayaan | Pengajuan, consent, dokumen, status |
| 6 | Kreditur | Pemeriksaan dan keputusan |
| 7 | AI Service | Tiga modul AI |
| 8 | Pengujian | Fungsi, keamanan, otorisasi |
| 9 | Deployment | Aplikasi siap pakai/demo |

---

## 17. Struktur Repository

```text
katering/
├── go.mod / go.sum / main.go
├── PRD-DapurDana.md
├── README.md
├── admin/        (handler.go, model.go, repository.go)
├── ai-service/   (business-assistant/, financial-analyzer/, credit-risk-analyzer/ — rencana)
├── auth/         (handler.go, model.go, repository.go)
├── database/     (koneksi.go)
├── kreditur/     (handler.go, model.go, repository.go)
├── owner/        (handler.go, model.go, repository.go)
├── publik/       (handler.go, model.go, repository.go)
├── static/
├── templates/    (admin/, auth/, kreditur/, owner/, publik/)
└── uploads/      (tidak boleh dilayani sebagai direktori statis)
```

Keberadaan folder tidak berarti fitur selesai; status implementasi harus diverifikasi terhadap kode aktual.

---

## 18. Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Transaksi tidak dicatat lengkap | Form sederhana, validasi, pengingat di dashboard |
| Bukti tidak sesuai | Validasi file, checksum duplikat, pemeriksaan manual |
| Hitung ganda pemasukan | Alur pesanan→pembayaran→transaksi, constraint unik |
| Hasil AI keliru | Konfirmasi manusia, audit, simpan status tinjauan |
| Kesimpulan AI berlebihan | Tampilkan dasar analisis dan keterbatasan |
| Akses data tidak berwenang | RBAC, cek kepemilikan, consent, audit log |
| Kebocoran file bukti | Penyimpanan non-publik, handler terproteksi |
| Pengajuan tidak lengkap | Checklist dokumen dan notifikasi |
| Laporan disalahartikan | Label basis kas, periode, sumber, catatan data |
| Layanan AI gagal | Pembukuan inti independen dari AI |

## 19. Batasan Produk

- DapurDana bukan bank atau lembaga pemberi pinjaman dan tidak menjamin persetujuan.
- Digital Credit Profile adalah dokumen pendukung, bukan skor kredit resmi.
- AI Credit Risk Analyzer tidak menggantikan keputusan Kreditur.
- AI Business Assistant tidak menjamin peningkatan keuntungan.
- AI Financial Analyzer hanya membantu klasifikasi dan pemeriksaan.
- Akurasi laporan bergantung pada kelengkapan dan kebenaran data pengguna.
- Integrasi lembaga pembiayaan memerlukan kerja sama dan persetujuan sesuai.

## 20. Definition of Done

Fitur selesai bila: sesuai kebutuhan; ada validasi input dan penanganan error; ada pemeriksaan autentikasi, role, dan kepemilikan; data tersimpan dan tampil benar; perubahan penting tercatat di audit log; diuji pada skenario normal dan gagal (termasuk akses lintas usaha); tampilan responsive; tidak ada bug kritis diketahui; dokumentasi diperbarui.

---

**DapurDana — Kelola Dapur, Bangun Masa Depan Finansial.**
