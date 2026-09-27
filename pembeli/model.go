package pembeli

import (
	"database/sql"
	"time"
)

// User merepresentasikan pengguna dengan role pembeli.
type User struct {
	ID        int64     `json:"id"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Produk merepresentasikan produk yang dibeli.
type Produk struct {
	ID           int64     `json:"id"`
	PenjualID    int64     `json:"penjual_id"`
	KategoriID   int64     `json:"kategori_id"`
	NamaProduk   string    `json:"nama_produk"`
	Deskripsi    string    `json:"deskripsi"`
	Harga        float64   `json:"harga"`
	Stok         int       `json:"stok"`
	Gambar       string    `json:"gambar"`
	Status       string    `json:"status"`
	NamaKategori string    `json:"nama_kategori,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Kategori merepresentasikan kategori produk.
type Kategori struct {
	ID           int64     `json:"id"`
	NamaKategori string    `json:"nama_kategori"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Pesanan merepresentasikan transaksi pembelian.
type Pesanan struct {
	ID               int64     `json:"id"`
	PembeliID        int64     `json:"pembeli_id"`
	NamaPembeli      string    `json:"nama_pembeli,omitempty"`
	TotalHarga       float64   `json:"total_harga"`
	Status           string    `json:"status"`
	AlamatPengiriman string    `json:"alamat_pengiriman"`
	Catatan          string    `json:"catatan"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// DetailPesanan merepresentasikan item dari pesanan.
type DetailPesanan struct {
	ID         int64   `json:"id"`
	PesananID  int64   `json:"pesanan_id"`
	ProdukID   int64   `json:"produk_id"`
	NamaProduk string  `json:"nama_produk,omitempty"`
	Jumlah     int     `json:"jumlah"`
	Harga      float64 `json:"harga"`
	Subtotal   float64 `json:"subtotal"`
}

// Pembayaran merepresentasikan status pembayaran suatu pesanan.
type Pembayaran struct {
	ID                int64        `json:"id"`
	PesananID         int64        `json:"pesanan_id"`
	Metode            string       `json:"metode"`
	Status            string       `json:"status"`
	TanggalPembayaran sql.NullTime `json:"tanggal_pembayaran"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}
