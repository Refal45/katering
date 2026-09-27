package publik

import "time"

// =============================================================================
// Produk — representasi satu baris tabel `produk` beserta nama kategori
// hasil JOIN dengan tabel `kategori`.
// =============================================================================
type Produk struct {
	ID           int
	PenjualID    int
	KategoriID   int
	NamaProduk   string
	Deskripsi    string
	Harga        float64
	Stok         int
	Gambar       string
	Status       string // 'aktif' | 'nonaktif'
	NamaKategori string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// =============================================================================
// Kategori — representasi satu baris tabel `kategori`.
// =============================================================================
type Kategori struct {
	ID           int
	NamaKategori string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// =============================================================================
// PesanKontak — representasi satu baris tabel `pesan_kontak`.
// =============================================================================
type PesanKontak struct {
	ID           int
	NamaLengkap  string
	Email        string
	NomorTelepon string
	Topik        string
	Pesan        string
	Status       string // 'baru' | 'dibaca' | 'dibalas'
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
