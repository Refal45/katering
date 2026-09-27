package admin

import "time"

// =============================================================================
// USER
// Sesuai tabel: users
// =============================================================================

type User struct {
	ID        uint64    `json:"id"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// =============================================================================
// KATEGORI
// Sesuai tabel: kategori
// =============================================================================

type Kategori struct {
	ID           uint64    `json:"id"`
	NamaKategori string    `json:"nama_kategori"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// =============================================================================
// PRODUK
// Sesuai tabel: produk
// =============================================================================

type Produk struct {
	ID         uint64    `json:"id"`
	PenjualID  uint64    `json:"penjual_id"`
	KategoriID uint64    `json:"kategori_id"`
	NamaProduk string    `json:"nama_produk"`
	Deskripsi  string    `json:"deskripsi"`
	Harga      float64   `json:"harga"`
	Stok       int       `json:"stok"`
	Gambar     string    `json:"gambar"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Relasi
	NamaPenjual  string `json:"nama_penjual"`
	NamaKategori string `json:"nama_kategori"`
}

// =============================================================================
// PESANAN
// Sesuai tabel: pesanan
// =============================================================================

type Pesanan struct {
	ID               uint64    `json:"id"`
	PembeliID        uint64    `json:"pembeli_id"`
	TotalHarga       float64   `json:"total_harga"`
	Status           string    `json:"status"`
	AlamatPengiriman string    `json:"alamat_pengiriman"`
	Catatan          string    `json:"catatan"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Relasi
	NamaPembeli  string `json:"nama_pembeli"`
	EmailPembeli string `json:"email_pembeli"`
}

// =============================================================================
// DETAIL PESANAN
// Sesuai tabel: detail_pesanan
// =============================================================================

type DetailPesanan struct {
	ID        uint64  `json:"id"`
	PesananID uint64  `json:"pesanan_id"`
	ProdukID  uint64  `json:"produk_id"`
	Jumlah    int     `json:"jumlah"`
	Harga     float64 `json:"harga"`
	Subtotal  float64 `json:"subtotal"`

	// Relasi
	NamaProduk string `json:"nama_produk"`
}

// =============================================================================
// PEMBAYARAN
// Sesuai tabel: pembayaran
// =============================================================================

type Pembayaran struct {
	ID                uint64     `json:"id"`
	PesananID         uint64     `json:"pesanan_id"`
	Metode            string     `json:"metode"`
	Status            string     `json:"status"`
	TanggalPembayaran *time.Time `json:"tanggal_pembayaran"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// =============================================================================
// DASHBOARD ADMIN
// Data ringkasan yang ditampilkan di dashboard
// =============================================================================

type Dashboard struct {
	TotalUser       int
	TotalPenjual    int
	TotalPembeli    int
	TotalProduk     int
	TotalKategori   int
	TotalPesanan    int
	TotalPendapatan float64
}

// =============================================================================
// DATA PESANAN + PEMBAYARAN
// Untuk halaman detail pesanan admin
// =============================================================================

type PesananDetail struct {
	Pesanan    Pesanan
	Detail     []DetailPesanan
	Pembayaran *Pembayaran
}

// =============================================================================
// FILTER PRODUK
// Digunakan jika nanti admin mempunyai pencarian/filter produk
// =============================================================================

type ProdukFilter struct {
	KataKunci  string
	KategoriID uint64
	Status     string
}

// =============================================================================
// FILTER USER
// Digunakan untuk pencarian/filter user admin
// =============================================================================

type UserFilter struct {
	KataKunci string
	Role      string
}

// =============================================================================
// FILTER PESANAN
// Digunakan untuk pencarian/filter pesanan admin
// =============================================================================

type PesananFilter struct {
	KataKunci string
	Status    string
}
