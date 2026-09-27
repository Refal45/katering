package penjual

import "time"

// ============================================================
// PENJUAL
// ============================================================

// Penjual merepresentasikan data penjual dari tabel users.
//
// Data penjual digunakan ketika:
// users.role = 'penjual'
type Penjual struct {
	ID       int64  `json:"id"`
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"-"`
	Role     string `json:"role"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ============================================================
// PRODUK
// ============================================================

// Produk merepresentasikan data dari tabel produk.
//
// Relasi:
//
// produk.penjual_id  -> users.id
// produk.kategori_id -> kategori.id
type Produk struct {
	ID         int64 `json:"id"`
	PenjualID  int64 `json:"penjual_id"`
	KategoriID int64 `json:"kategori_id"`

	NamaProduk string  `json:"nama_produk"`
	Deskripsi  *string `json:"deskripsi,omitempty"`
	Harga      float64 `json:"harga"`
	Stok       int     `json:"stok"`
	Gambar     *string `json:"gambar,omitempty"`
	Status     string  `json:"status"`

	// Nama kategori berasal dari JOIN tabel kategori.
	NamaKategori string `json:"nama_kategori,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ============================================================
// KATEGORI
// ============================================================

// Kategori merepresentasikan data dari tabel kategori.
type Kategori struct {
	ID           int64  `json:"id"`
	NamaKategori string `json:"nama_kategori"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ============================================================
// PESANAN
// ============================================================

// Pesanan merepresentasikan data dari tabel pesanan.
//
// Relasi:
//
// pesanan.pembeli_id -> users.id
//
// Tabel pesanan tidak mempunyai penjual_id.
// Untuk mengetahui pesanan milik penjual, relasinya:
//
// pesanan
//
//	↓
//
// detail_pesanan
//
//	↓
//
// produk
//
//	↓
//
// users
type Pesanan struct {
	ID        int64 `json:"id"`
	PembeliID int64 `json:"pembeli_id"`

	// Hasil JOIN dengan tabel users.
	NamaPembeli string `json:"nama_pembeli,omitempty"`

	TotalHarga float64 `json:"total_harga"`
	Status     string  `json:"status"`

	AlamatPengiriman string  `json:"alamat_pengiriman"`
	Catatan          *string `json:"catatan,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ============================================================
// DETAIL PESANAN
// ============================================================

// DetailPesanan merepresentasikan data dari tabel
// detail_pesanan.
//
// Relasi:
//
// detail_pesanan.pesanan_id -> pesanan.id
// detail_pesanan.produk_id  -> produk.id
type DetailPesanan struct {
	ID        int64 `json:"id"`
	PesananID int64 `json:"pesanan_id"`
	ProdukID  int64 `json:"produk_id"`

	Jumlah   int     `json:"jumlah"`
	Harga    float64 `json:"harga"`
	Subtotal float64 `json:"subtotal"`

	// Hasil JOIN dengan tabel produk.
	NamaProduk string `json:"nama_produk,omitempty"`
}

// ============================================================
// PEMBAYARAN
// ============================================================

// Pembayaran merepresentasikan data dari tabel pembayaran.
//
// tanggal_pembayaran dapat bernilai NULL,
// sehingga menggunakan *time.Time.
type Pembayaran struct {
	ID        int64 `json:"id"`
	PesananID int64 `json:"pesanan_id"`

	Metode string `json:"metode"`
	Status string `json:"status"`

	// Bisa NULL di database.
	TanggalPembayaran *time.Time `json:"tanggal_pembayaran,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ============================================================
// PRODUK PESANAN
// ============================================================

// ProdukPesanan adalah model hasil JOIN,
// bukan tabel database secara langsung.
//
// Model ini digunakan untuk halaman:
//
// - Daftar pesanan penjual
// - Detail pesanan
// - Informasi pembeli
// - Informasi produk
// - Update status pesanan
type ProdukPesanan struct {
	// Data detail pesanan.
	DetailID  int64 `json:"detail_id"`
	PesananID int64 `json:"pesanan_id"`
	ProdukID  int64 `json:"produk_id"`

	// Data produk.
	NamaProduk string  `json:"nama_produk"`
	Jumlah     int     `json:"jumlah"`
	Harga      float64 `json:"harga"`
	Subtotal   float64 `json:"subtotal"`

	// Data pembeli.
	PembeliID   int64  `json:"pembeli_id"`
	NamaPembeli string `json:"nama_pembeli"`

	// Data pesanan.
	TotalPesanan     float64   `json:"total_pesanan"`
	StatusPesanan    string    `json:"status_pesanan"`
	AlamatPengiriman string    `json:"alamat_pengiriman"`
	Catatan          *string   `json:"catatan,omitempty"`
	TanggalPesanan   time.Time `json:"tanggal_pesanan"`
}
