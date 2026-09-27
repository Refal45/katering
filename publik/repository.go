package publik

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// =============================================================================
// Repository
// =============================================================================

// Repository menangani seluruh akses database untuk halaman publik.
type Repository struct {
	DB *sql.DB
}

// =============================================================================
// HELPER
// =============================================================================

// validateDB memastikan repository memiliki koneksi database.
func (r *Repository) validateDB() error {
	if r == nil {
		return errors.New("repository tidak boleh nil")
	}

	if r.DB == nil {
		return errors.New("koneksi database tidak tersedia")
	}

	return nil
}

// =============================================================================
// PRODUK
// =============================================================================

// GetProduk mengambil seluruh produk yang berstatus aktif.
// Produk terbaru ditampilkan terlebih dahulu.
func (r *Repository) GetProduk() ([]Produk, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	query := `
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			COALESCE(p.deskripsi, '') AS deskripsi,
			p.harga,
			p.stok,
			COALESCE(p.gambar, '') AS gambar,
			p.status,
			k.nama_kategori,
			p.created_at,
			p.updated_at
		FROM produk p
		INNER JOIN kategori k
			ON p.kategori_id = k.id
		WHERE p.status = 'aktif'
		ORDER BY p.created_at DESC, p.id DESC
	`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil produk: %w", err)
	}

	defer rows.Close()

	produkList := make([]Produk, 0)

	for rows.Next() {
		var produk Produk

		err := rows.Scan(
			&produk.ID,
			&produk.PenjualID,
			&produk.KategoriID,
			&produk.NamaProduk,
			&produk.Deskripsi,
			&produk.Harga,
			&produk.Stok,
			&produk.Gambar,
			&produk.Status,
			&produk.NamaKategori,
			&produk.CreatedAt,
			&produk.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("gagal membaca data produk: %w", err)
		}

		produkList = append(produkList, produk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error membaca daftar produk: %w", err)
	}

	return produkList, nil
}

// =============================================================================
// PRODUK BY ID
// =============================================================================

// GetProdukByID mengambil satu produk aktif berdasarkan ID.
//
// Jika produk tidak ditemukan:
// return nil, nil
func (r *Repository) GetProdukByID(id int) (*Produk, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if id <= 0 {
		return nil, errors.New("id produk tidak valid")
	}

	query := `
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			COALESCE(p.deskripsi, '') AS deskripsi,
			p.harga,
			p.stok,
			COALESCE(p.gambar, '') AS gambar,
			p.status,
			k.nama_kategori,
			p.created_at,
			p.updated_at
		FROM produk p
		INNER JOIN kategori k
			ON p.kategori_id = k.id
		WHERE p.id = ?
			AND p.status = 'aktif'
		LIMIT 1
	`

	var produk Produk

	err := r.DB.QueryRow(query, id).Scan(
		&produk.ID,
		&produk.PenjualID,
		&produk.KategoriID,
		&produk.NamaProduk,
		&produk.Deskripsi,
		&produk.Harga,
		&produk.Stok,
		&produk.Gambar,
		&produk.Status,
		&produk.NamaKategori,
		&produk.CreatedAt,
		&produk.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil produk %d: %w", id, err)
	}

	return &produk, nil
}

// =============================================================================
// PRODUK BY KATEGORI
// =============================================================================

// GetProdukByKategori mengambil produk aktif berdasarkan kategori.
func (r *Repository) GetProdukByKategori(kategoriID int) ([]Produk, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if kategoriID <= 0 {
		return nil, errors.New("id kategori tidak valid")
	}

	query := `
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			COALESCE(p.deskripsi, '') AS deskripsi,
			p.harga,
			p.stok,
			COALESCE(p.gambar, '') AS gambar,
			p.status,
			k.nama_kategori,
			p.created_at,
			p.updated_at
		FROM produk p
		INNER JOIN kategori k
			ON p.kategori_id = k.id
		WHERE p.kategori_id = ?
			AND p.status = 'aktif'
		ORDER BY p.created_at DESC, p.id DESC
	`

	rows, err := r.DB.Query(query, kategoriID)
	if err != nil {
		return nil, fmt.Errorf(
			"gagal mengambil produk kategori %d: %w",
			kategoriID,
			err,
		)
	}

	defer rows.Close()

	produkList := make([]Produk, 0)

	for rows.Next() {
		var produk Produk

		err := rows.Scan(
			&produk.ID,
			&produk.PenjualID,
			&produk.KategoriID,
			&produk.NamaProduk,
			&produk.Deskripsi,
			&produk.Harga,
			&produk.Stok,
			&produk.Gambar,
			&produk.Status,
			&produk.NamaKategori,
			&produk.CreatedAt,
			&produk.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"gagal membaca produk kategori: %w",
				err,
			)
		}

		produkList = append(produkList, produk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"error membaca produk kategori: %w",
			err,
		)
	}

	return produkList, nil
}

// =============================================================================
// KATEGORI
// =============================================================================

// GetKategori mengambil seluruh kategori.
func (r *Repository) GetKategori() ([]Kategori, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	query := `
		SELECT
			id,
			nama_kategori,
			created_at,
			updated_at
		FROM kategori
		ORDER BY nama_kategori ASC, id ASC
	`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf(
			"gagal mengambil kategori: %w",
			err,
		)
	}

	defer rows.Close()

	kategoriList := make([]Kategori, 0)

	for rows.Next() {
		var kategori Kategori

		err := rows.Scan(
			&kategori.ID,
			&kategori.NamaKategori,
			&kategori.CreatedAt,
			&kategori.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"gagal membaca kategori: %w",
				err,
			)
		}

		kategoriList = append(kategoriList, kategori)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"error membaca daftar kategori: %w",
			err,
		)
	}

	return kategoriList, nil
}

// =============================================================================
// KATEGORI BY ID
// =============================================================================

// GetKategoriByID mengambil satu kategori berdasarkan ID.
func (r *Repository) GetKategoriByID(id int) (*Kategori, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if id <= 0 {
		return nil, errors.New("id kategori tidak valid")
	}

	query := `
		SELECT
			id,
			nama_kategori,
			created_at,
			updated_at
		FROM kategori
		WHERE id = ?
		LIMIT 1
	`

	var kategori Kategori

	err := r.DB.QueryRow(query, id).Scan(
		&kategori.ID,
		&kategori.NamaKategori,
		&kategori.CreatedAt,
		&kategori.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"gagal mengambil kategori %d: %w",
			id,
			err,
		)
	}

	return &kategori, nil
}

// =============================================================================
// PESAN KONTAK
// =============================================================================

// InsertPesanKontak menyimpan pesan kontak ke database.
//
// Field yang digunakan:
//
//	nama_lengkap
//	email
//	nomor_telepon
//	topik
//	pesan
//	status
//
// Status otomatis menjadi "baru" jika kosong.
func (r *Repository) InsertPesanKontak(p PesanKontak) (int64, error) {
	if err := r.validateDB(); err != nil {
		return 0, err
	}

	// Bersihkan input.
	p.NamaLengkap = strings.TrimSpace(p.NamaLengkap)
	p.Email = strings.TrimSpace(p.Email)
	p.NomorTelepon = strings.TrimSpace(p.NomorTelepon)
	p.Topik = strings.TrimSpace(p.Topik)
	p.Pesan = strings.TrimSpace(p.Pesan)
	p.Status = strings.TrimSpace(p.Status)

	// Validasi field wajib.
	if p.NamaLengkap == "" {
		return 0, errors.New("nama wajib diisi")
	}

	if p.Email == "" {
		return 0, errors.New("email wajib diisi")
	}

	if p.Pesan == "" {
		return 0, errors.New("pesan wajib diisi")
	}

	// Validasi panjang.
	if len(p.NamaLengkap) > 100 {
		return 0, errors.New(
			"nama maksimal 100 karakter",
		)
	}

	if len(p.Email) > 150 {
		return 0, errors.New(
			"email maksimal 150 karakter",
		)
	}

	if len(p.NomorTelepon) > 30 {
		return 0, errors.New(
			"nomor telepon maksimal 30 karakter",
		)
	}

	if len(p.Topik) > 150 {
		return 0, errors.New(
			"topik maksimal 150 karakter",
		)
	}

	if len(p.Pesan) > 5000 {
		return 0, errors.New(
			"pesan maksimal 5000 karakter",
		)
	}

	if p.Status == "" {
		p.Status = "baru"
	}

	// Batasi status agar tidak memasukkan nilai sembarangan.
	switch p.Status {
	case "baru", "dibaca", "dibalas":
		// valid
	default:
		return 0, errors.New("status pesan tidak valid")
	}

	query := `
		INSERT INTO pesan_kontak (
			nama_lengkap,
			email,
			nomor_telepon,
			topik,
			pesan,
			status
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := r.DB.Exec(
		query,
		p.NamaLengkap,
		p.Email,
		p.NomorTelepon,
		p.Topik,
		p.Pesan,
		p.Status,
	)

	if err != nil {
		return 0, fmt.Errorf(
			"gagal menyimpan pesan kontak: %w",
			err,
		)
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, fmt.Errorf(
			"gagal mendapatkan id pesan kontak: %w",
			err,
		)
	}

	return id, nil
}

// =============================================================================
// GET PESAN KONTAK
// =============================================================================

// GetPesanKontak mengambil seluruh pesan kontak.
//
// Method ini dapat digunakan oleh admin.
func (r *Repository) GetPesanKontak() ([]PesanKontak, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	query := `
		SELECT
			id,
			COALESCE(nama_lengkap, ''),
			COALESCE(email, ''),
			COALESCE(nomor_telepon, ''),
			COALESCE(topik, ''),
			COALESCE(pesan, ''),
			COALESCE(status, 'baru'),
			created_at,
			updated_at
		FROM pesan_kontak
		ORDER BY created_at DESC, id DESC
	`

	rows, err := r.DB.Query(query)

	if err != nil {
		return nil, fmt.Errorf(
			"gagal mengambil pesan kontak: %w",
			err,
		)
	}

	defer rows.Close()

	list := make([]PesanKontak, 0)

	for rows.Next() {
		var p PesanKontak

		err := rows.Scan(
			&p.ID,
			&p.NamaLengkap,
			&p.Email,
			&p.NomorTelepon,
			&p.Topik,
			&p.Pesan,
			&p.Status,
			&p.CreatedAt,
			&p.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"gagal membaca pesan kontak: %w",
				err,
			)
		}

		list = append(list, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"error membaca pesan kontak: %w",
			err,
		)
	}

	return list, nil
}

// =============================================================================
// GET PESAN KONTAK BY ID
// =============================================================================

// GetPesanKontakByID mengambil satu pesan kontak berdasarkan ID.
func (r *Repository) GetPesanKontakByID(id int) (*PesanKontak, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if id <= 0 {
		return nil, errors.New(
			"id pesan kontak tidak valid",
		)
	}

	query := `
		SELECT
			id,
			COALESCE(nama_lengkap, ''),
			COALESCE(email, ''),
			COALESCE(nomor_telepon, ''),
			COALESCE(topik, ''),
			COALESCE(pesan, ''),
			COALESCE(status, 'baru'),
			created_at,
			updated_at
		FROM pesan_kontak
		WHERE id = ?
		LIMIT 1
	`

	var p PesanKontak

	err := r.DB.QueryRow(query, id).Scan(
		&p.ID,
		&p.NamaLengkap,
		&p.Email,
		&p.NomorTelepon,
		&p.Topik,
		&p.Pesan,
		&p.Status,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"gagal mengambil pesan kontak %d: %w",
			id,
			err,
		)
	}

	return &p, nil
}

// =============================================================================
// UPDATE STATUS PESAN KONTAK
// =============================================================================

// UpdateStatusPesanKontak mengubah status pesan.
//
// Status yang diperbolehkan:
//
//	baru
//	dibaca
//	dibalas
func (r *Repository) UpdateStatusPesanKontak(
	id int,
	status string,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if id <= 0 {
		return errors.New(
			"id pesan kontak tidak valid",
		)
	}

	status = strings.TrimSpace(
		strings.ToLower(status),
	)

	switch status {
	case "baru", "dibaca", "dibalas":
		// valid
	default:
		return errors.New(
			"status pesan tidak valid",
		)
	}

	query := `
		UPDATE pesan_kontak
		SET status = ?
		WHERE id = ?
	`

	result, err := r.DB.Exec(
		query,
		status,
		id,
	)

	if err != nil {
		return fmt.Errorf(
			"gagal mengubah status pesan kontak: %w",
			err,
		)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"gagal memeriksa perubahan status: %w",
			err,
		)
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// =============================================================================
// HAPUS PESAN KONTAK
// =============================================================================

// DeletePesanKontak menghapus satu pesan kontak berdasarkan ID.
//
// Method ini disediakan agar repository siap digunakan oleh admin.
func (r *Repository) DeletePesanKontak(id int) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if id <= 0 {
		return errors.New(
			"id pesan kontak tidak valid",
		)
	}

	query := `
		DELETE FROM pesan_kontak
		WHERE id = ?
	`

	result, err := r.DB.Exec(query, id)

	if err != nil {
		return fmt.Errorf(
			"gagal menghapus pesan kontak: %w",
			err,
		)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf(
			"gagal memeriksa penghapusan pesan kontak: %w",
			err,
		)
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
