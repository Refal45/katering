package penjual

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ============================================================
// REPOSITORY
// ============================================================

// Repository menangani seluruh akses database untuk penjual.
type Repository struct {
	DB *sql.DB
}

// NewRepository membuat repository baru.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		DB: db,
	}
}

// validateDB memastikan koneksi database tersedia.
func (r *Repository) validateDB() error {
	if r == nil {
		return errors.New("repository penjual tidak tersedia")
	}

	if r.DB == nil {
		return errors.New("koneksi database tidak tersedia")
	}

	return nil
}

// ============================================================
// PROFIL PENJUAL
// ============================================================

// GetPenjualByID mengambil data penjual berdasarkan ID.
func (r *Repository) GetPenjualByID(id int64) (*Penjual, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if id <= 0 {
		return nil, errors.New("ID penjual tidak valid")
	}

	var penjual Penjual

	query := `
		SELECT
			id,
			nama,
			email,
			password,
			role,
			created_at,
			updated_at
		FROM users
		WHERE id = ?
		  AND LOWER(TRIM(role)) = 'penjual'
		LIMIT 1
	`

	err := r.DB.QueryRow(query, id).Scan(
		&penjual.ID,
		&penjual.Nama,
		&penjual.Email,
		&penjual.Password,
		&penjual.Role,
		&penjual.CreatedAt,
		&penjual.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("penjual tidak ditemukan")
		}

		return nil, fmt.Errorf("gagal mengambil data penjual: %w", err)
	}

	return &penjual, nil
}

// UpdateProfil mengubah nama dan email penjual.
func (r *Repository) UpdateProfil(
	id int64,
	nama string,
	email string,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if id <= 0 {
		return errors.New("ID penjual tidak valid")
	}

	nama = strings.TrimSpace(nama)
	email = strings.TrimSpace(email)

	if nama == "" {
		return errors.New("nama tidak boleh kosong")
	}

	if email == "" {
		return errors.New("email tidak boleh kosong")
	}

	query := `
		UPDATE users
		SET
			nama = ?,
			email = ?
		WHERE id = ?
		  AND LOWER(TRIM(role)) = 'penjual'
	`

	result, err := r.DB.Exec(query, nama, email, id)
	if err != nil {
		return fmt.Errorf("gagal mengubah profil penjual: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa perubahan profil: %w", err)
	}

	if rows == 0 {
		// RowsAffected bisa 0 jika data sebenarnya tidak berubah.
		var exists int

		err = r.DB.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE id = ?
			  AND LOWER(TRIM(role)) = 'penjual'
		`, id).Scan(&exists)

		if err != nil {
			return fmt.Errorf("gagal memeriksa data penjual: %w", err)
		}

		if exists == 0 {
			return errors.New("data penjual tidak ditemukan")
		}
	}

	return nil
}

// UpdatePassword mengubah password penjual.
func (r *Repository) UpdatePassword(
	id int64,
	password string,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if id <= 0 {
		return errors.New("ID penjual tidak valid")
	}

	if strings.TrimSpace(password) == "" {
		return errors.New("password tidak boleh kosong")
	}

	query := `
		UPDATE users
		SET password = ?
		WHERE id = ?
		  AND LOWER(TRIM(role)) = 'penjual'
	`

	result, err := r.DB.Exec(query, password, id)
	if err != nil {
		return fmt.Errorf("gagal mengubah password: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa perubahan password: %w", err)
	}

	if rows == 0 {
		var exists int

		err = r.DB.QueryRow(`
			SELECT COUNT(*)
			FROM users
			WHERE id = ?
			  AND LOWER(TRIM(role)) = 'penjual'
		`, id).Scan(&exists)

		if err != nil {
			return fmt.Errorf("gagal memeriksa data penjual: %w", err)
		}

		if exists == 0 {
			return errors.New("penjual tidak ditemukan")
		}
	}

	return nil
}

// ============================================================
// PRODUK
// ============================================================

// GetProdukByPenjual mengambil semua produk milik penjual.
func (r *Repository) GetProdukByPenjual(
	penjualID int64,
) ([]Produk, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if penjualID <= 0 {
		return nil, errors.New("ID penjual tidak valid")
	}

	query := `
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			p.deskripsi,
			p.harga,
			p.stok,
			p.gambar,
			p.status,
			COALESCE(k.nama_kategori, ''),
			p.created_at,
			p.updated_at
		FROM produk p
		LEFT JOIN kategori k
			ON k.id = p.kategori_id
		WHERE p.penjual_id = ?
		ORDER BY p.created_at DESC, p.id DESC
	`

	rows, err := r.DB.Query(query, penjualID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil produk penjual: %w", err)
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
		return nil, fmt.Errorf("gagal membaca daftar produk: %w", err)
	}

	return produkList, nil
}

// GetProdukByID mengambil satu produk milik penjual.
func (r *Repository) GetProdukByID(
	produkID int64,
	penjualID int64,
) (*Produk, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if produkID <= 0 || penjualID <= 0 {
		return nil, errors.New("ID produk atau penjual tidak valid")
	}

	var produk Produk

	query := `
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			p.deskripsi,
			p.harga,
			p.stok,
			p.gambar,
			p.status,
			COALESCE(k.nama_kategori, ''),
			p.created_at,
			p.updated_at
		FROM produk p
		LEFT JOIN kategori k
			ON k.id = p.kategori_id
		WHERE p.id = ?
		  AND p.penjual_id = ?
		LIMIT 1
	`

	err := r.DB.QueryRow(
		query,
		produkID,
		penjualID,
	).Scan(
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
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("produk tidak ditemukan")
		}

		return nil, fmt.Errorf("gagal mengambil produk: %w", err)
	}

	return &produk, nil
}

// CreateProduk menambahkan produk baru.
func (r *Repository) CreateProduk(produk *Produk) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if produk == nil {
		return errors.New("data produk tidak boleh nil")
	}

	if produk.PenjualID <= 0 {
		return errors.New("ID penjual tidak valid")
	}

	if strings.TrimSpace(produk.NamaProduk) == "" {
		return errors.New("nama produk tidak boleh kosong")
	}

	if produk.Harga < 0 {
		return errors.New("harga tidak boleh kurang dari 0")
	}

	if produk.Stok < 0 {
		return errors.New("stok tidak boleh kurang dari 0")
	}

	query := `
		INSERT INTO produk (
			penjual_id,
			kategori_id,
			nama_produk,
			deskripsi,
			harga,
			stok,
			gambar,
			status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := r.DB.Exec(
		query,
		produk.PenjualID,
		produk.KategoriID,
		strings.TrimSpace(produk.NamaProduk),
		produk.Deskripsi,
		produk.Harga,
		produk.Stok,
		produk.Gambar,
		produk.Status,
	)

	if err != nil {
		return fmt.Errorf("gagal menambahkan produk: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("gagal mengambil ID produk baru: %w", err)
	}

	produk.ID = id

	return nil
}

// UpdateProduk mengubah produk milik penjual.
func (r *Repository) UpdateProduk(produk *Produk) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if produk == nil {
		return errors.New("data produk tidak boleh nil")
	}

	if produk.ID <= 0 || produk.PenjualID <= 0 {
		return errors.New("ID produk atau penjual tidak valid")
	}

	if strings.TrimSpace(produk.NamaProduk) == "" {
		return errors.New("nama produk tidak boleh kosong")
	}

	if produk.Harga < 0 {
		return errors.New("harga tidak boleh kurang dari 0")
	}

	if produk.Stok < 0 {
		return errors.New("stok tidak boleh kurang dari 0")
	}

	query := `
		UPDATE produk
		SET
			kategori_id = ?,
			nama_produk = ?,
			deskripsi = ?,
			harga = ?,
			stok = ?,
			gambar = ?,
			status = ?
		WHERE id = ?
		  AND penjual_id = ?
	`

	result, err := r.DB.Exec(
		query,
		produk.KategoriID,
		strings.TrimSpace(produk.NamaProduk),
		produk.Deskripsi,
		produk.Harga,
		produk.Stok,
		produk.Gambar,
		produk.Status,
		produk.ID,
		produk.PenjualID,
	)

	if err != nil {
		return fmt.Errorf("gagal mengubah produk: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa perubahan produk: %w", err)
	}

	if rows == 0 {
		var exists int

		err = r.DB.QueryRow(`
			SELECT COUNT(*)
			FROM produk
			WHERE id = ?
			  AND penjual_id = ?
		`, produk.ID, produk.PenjualID).Scan(&exists)

		if err != nil {
			return fmt.Errorf("gagal memeriksa produk: %w", err)
		}

		if exists == 0 {
			return errors.New("produk tidak ditemukan atau bukan milik penjual")
		}
	}

	return nil
}

// DeleteProduk menghapus produk milik penjual.
func (r *Repository) DeleteProduk(
	produkID int64,
	penjualID int64,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if produkID <= 0 || penjualID <= 0 {
		return errors.New("ID produk atau penjual tidak valid")
	}

	query := `
		DELETE FROM produk
		WHERE id = ?
		  AND penjual_id = ?
	`

	result, err := r.DB.Exec(
		query,
		produkID,
		penjualID,
	)

	if err != nil {
		return fmt.Errorf("gagal menghapus produk: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa penghapusan produk: %w", err)
	}

	if rows == 0 {
		return errors.New("produk tidak ditemukan atau bukan milik penjual")
	}

	return nil
}

// UpdateStok mengubah stok produk.
func (r *Repository) UpdateStok(
	produkID int64,
	penjualID int64,
	stok int,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if produkID <= 0 || penjualID <= 0 {
		return errors.New("ID produk atau penjual tidak valid")
	}

	if stok < 0 {
		return errors.New("stok tidak boleh kurang dari 0")
	}

	query := `
		UPDATE produk
		SET stok = ?
		WHERE id = ?
		  AND penjual_id = ?
	`

	result, err := r.DB.Exec(
		query,
		stok,
		produkID,
		penjualID,
	)

	if err != nil {
		return fmt.Errorf("gagal mengubah stok: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa stok: %w", err)
	}

	if rows == 0 {
		var exists int

		err = r.DB.QueryRow(`
			SELECT COUNT(*)
			FROM produk
			WHERE id = ?
			  AND penjual_id = ?
		`, produkID, penjualID).Scan(&exists)

		if err != nil {
			return fmt.Errorf("gagal memeriksa produk: %w", err)
		}

		if exists == 0 {
			return errors.New("produk tidak ditemukan")
		}
	}

	return nil
}

// UpdateStatusProduk mengubah status aktif/nonaktif produk.
func (r *Repository) UpdateStatusProduk(
	produkID int64,
	penjualID int64,
	status string,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if produkID <= 0 || penjualID <= 0 {
		return errors.New("ID produk atau penjual tidak valid")
	}

	status = strings.ToLower(strings.TrimSpace(status))

	if status != "aktif" && status != "nonaktif" {
		return errors.New("status produk tidak valid")
	}

	query := `
		UPDATE produk
		SET status = ?
		WHERE id = ?
		  AND penjual_id = ?
	`

	result, err := r.DB.Exec(
		query,
		status,
		produkID,
		penjualID,
	)

	if err != nil {
		return fmt.Errorf("gagal mengubah status produk: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa status produk: %w", err)
	}

	if rows == 0 {
		var exists int

		err = r.DB.QueryRow(`
			SELECT COUNT(*)
			FROM produk
			WHERE id = ?
			  AND penjual_id = ?
		`, produkID, penjualID).Scan(&exists)

		if err != nil {
			return fmt.Errorf("gagal memeriksa produk: %w", err)
		}

		if exists == 0 {
			return errors.New("produk tidak ditemukan")
		}
	}

	return nil
}

// ============================================================
// KATEGORI
// ============================================================

// GetKategori mengambil semua kategori.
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
		return nil, fmt.Errorf("gagal mengambil kategori: %w", err)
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
			return nil, fmt.Errorf("gagal membaca kategori: %w", err)
		}

		kategoriList = append(kategoriList, kategori)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar kategori: %w", err)
	}

	return kategoriList, nil
}

// GetKategoriByID mengambil satu kategori.
func (r *Repository) GetKategoriByID(id int64) (*Kategori, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if id <= 0 {
		return nil, errors.New("ID kategori tidak valid")
	}

	var kategori Kategori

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

	err := r.DB.QueryRow(query, id).Scan(
		&kategori.ID,
		&kategori.NamaKategori,
		&kategori.CreatedAt,
		&kategori.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("kategori tidak ditemukan")
		}

		return nil, fmt.Errorf("gagal mengambil kategori: %w", err)
	}

	return &kategori, nil
}

// ============================================================
// PESANAN PENJUAL
// ============================================================

// GetPesananByPenjual mengambil semua detail pesanan
// yang mengandung produk milik penjual.
func (r *Repository) GetPesananByPenjual(
	penjualID int64,
) ([]ProdukPesanan, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if penjualID <= 0 {
		return nil, errors.New("ID penjual tidak valid")
	}

	query := `
		SELECT
			dp.id AS detail_id,
			dp.pesanan_id,
			dp.produk_id,

			p.nama_produk,

			dp.jumlah,
			dp.harga,
			dp.subtotal,

			ps.pembeli_id,
			COALESCE(u.nama, '') AS nama_pembeli,

			ps.total_harga,
			ps.status AS status_pesanan,
			COALESCE(ps.alamat_pengiriman, '') AS alamat_pengiriman,
			COALESCE(ps.catatan, '') AS catatan,
			ps.created_at AS tanggal_pesanan

		FROM detail_pesanan dp

		INNER JOIN produk p
			ON p.id = dp.produk_id

		INNER JOIN pesanan ps
			ON ps.id = dp.pesanan_id

		LEFT JOIN users u
			ON u.id = ps.pembeli_id

		WHERE p.penjual_id = ?

		ORDER BY ps.created_at DESC, dp.id DESC
	`

	rows, err := r.DB.Query(query, penjualID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil pesanan penjual: %w", err)
	}
	defer rows.Close()

	pesananList := make([]ProdukPesanan, 0)

	for rows.Next() {
		var pesanan ProdukPesanan

		err := rows.Scan(
			&pesanan.DetailID,
			&pesanan.PesananID,
			&pesanan.ProdukID,
			&pesanan.NamaProduk,
			&pesanan.Jumlah,
			&pesanan.Harga,
			&pesanan.Subtotal,
			&pesanan.PembeliID,
			&pesanan.NamaPembeli,
			&pesanan.TotalPesanan,
			&pesanan.StatusPesanan,
			&pesanan.AlamatPengiriman,
			&pesanan.Catatan,
			&pesanan.TanggalPesanan,
		)

		if err != nil {
			return nil, fmt.Errorf("gagal membaca pesanan: %w", err)
		}

		pesananList = append(pesananList, pesanan)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar pesanan: %w", err)
	}

	return pesananList, nil
}

// GetPesananDetailByID mengambil detail pesanan tertentu
// yang mengandung produk milik penjual.
func (r *Repository) GetPesananDetailByID(
	pesananID int64,
	penjualID int64,
) ([]ProdukPesanan, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if pesananID <= 0 || penjualID <= 0 {
		return nil, errors.New("ID pesanan atau penjual tidak valid")
	}

	query := `
		SELECT
			dp.id AS detail_id,
			dp.pesanan_id,
			dp.produk_id,

			p.nama_produk,

			dp.jumlah,
			dp.harga,
			dp.subtotal,

			ps.pembeli_id,
			COALESCE(u.nama, '') AS nama_pembeli,

			ps.total_harga,
			ps.status AS status_pesanan,
			COALESCE(ps.alamat_pengiriman, '') AS alamat_pengiriman,
			COALESCE(ps.catatan, '') AS catatan,
			ps.created_at AS tanggal_pesanan

		FROM detail_pesanan dp

		INNER JOIN produk p
			ON p.id = dp.produk_id

		INNER JOIN pesanan ps
			ON ps.id = dp.pesanan_id

		LEFT JOIN users u
			ON u.id = ps.pembeli_id

		WHERE ps.id = ?
		  AND p.penjual_id = ?

		ORDER BY dp.id ASC
	`

	rows, err := r.DB.Query(
		query,
		pesananID,
		penjualID,
	)

	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail pesanan: %w", err)
	}
	defer rows.Close()

	detailList := make([]ProdukPesanan, 0)

	for rows.Next() {
		var detail ProdukPesanan

		err := rows.Scan(
			&detail.DetailID,
			&detail.PesananID,
			&detail.ProdukID,
			&detail.NamaProduk,
			&detail.Jumlah,
			&detail.Harga,
			&detail.Subtotal,
			&detail.PembeliID,
			&detail.NamaPembeli,
			&detail.TotalPesanan,
			&detail.StatusPesanan,
			&detail.AlamatPengiriman,
			&detail.Catatan,
			&detail.TanggalPesanan,
		)

		if err != nil {
			return nil, fmt.Errorf("gagal membaca detail pesanan: %w", err)
		}

		detailList = append(detailList, detail)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca detail pesanan: %w", err)
	}

	if len(detailList) == 0 {
		return nil, errors.New("pesanan tidak ditemukan")
	}

	return detailList, nil
}

// ============================================================
// UPDATE STATUS PESANAN
// ============================================================

// UpdateStatusPesanan mengubah status pesanan.
//
// Penjual hanya dapat mengubah pesanan yang memiliki minimal
// satu produk milik penjual tersebut.
func (r *Repository) UpdateStatusPesanan(
	pesananID int64,
	penjualID int64,
	status string,
) error {
	if err := r.validateDB(); err != nil {
		return err
	}

	if pesananID <= 0 || penjualID <= 0 {
		return errors.New("ID pesanan atau penjual tidak valid")
	}

	status = strings.ToLower(strings.TrimSpace(status))

	validStatus := map[string]bool{
		"menunggu_pembayaran": true,
		"dibayar":             true,
		"diproses":            true,
		"dikirim":             true,
		"selesai":             true,
		"dibatalkan":          true,
	}

	if !validStatus[status] {
		return errors.New("status pesanan tidak valid")
	}

	query := `
		UPDATE pesanan
		SET status = ?
		WHERE id = ?
		  AND EXISTS (
				SELECT 1
				FROM detail_pesanan dp
				INNER JOIN produk p
					ON p.id = dp.produk_id
				WHERE dp.pesanan_id = pesanan.id
				  AND p.penjual_id = ?
		  )
	`

	result, err := r.DB.Exec(
		query,
		status,
		pesananID,
		penjualID,
	)

	if err != nil {
		return fmt.Errorf("gagal mengubah status pesanan: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa status pesanan: %w", err)
	}

	if rows == 0 {
		// Bisa saja status memang sama.
		var exists int

		err = r.DB.QueryRow(`
			SELECT COUNT(*)
			FROM pesanan ps
			WHERE ps.id = ?
			  AND EXISTS (
					SELECT 1
					FROM detail_pesanan dp
					INNER JOIN produk p
						ON p.id = dp.produk_id
					WHERE dp.pesanan_id = ps.id
					  AND p.penjual_id = ?
			  )
		`, pesananID, penjualID).Scan(&exists)

		if err != nil {
			return fmt.Errorf("gagal memeriksa pesanan: %w", err)
		}

		if exists == 0 {
			return errors.New(
				"pesanan tidak ditemukan atau bukan milik penjual",
			)
		}
	}

	return nil
}

// ============================================================
// PEMBAYARAN
// ============================================================

// GetPembayaranByPesanan mengambil data pembayaran
// dari pesanan yang memiliki produk milik penjual.
func (r *Repository) GetPembayaranByPesanan(
	pesananID int64,
	penjualID int64,
) (*Pembayaran, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if pesananID <= 0 || penjualID <= 0 {
		return nil, errors.New("ID pesanan atau penjual tidak valid")
	}

	var pembayaran Pembayaran

	query := `
		SELECT
			pb.id,
			pb.pesanan_id,
			pb.metode,
			pb.status,
			pb.tanggal_pembayaran,
			pb.created_at,
			pb.updated_at

		FROM pembayaran pb

		INNER JOIN pesanan ps
			ON ps.id = pb.pesanan_id

		WHERE pb.pesanan_id = ?

		  AND EXISTS (
				SELECT 1
				FROM detail_pesanan dp
				INNER JOIN produk p
					ON p.id = dp.produk_id
				WHERE dp.pesanan_id = ps.id
				  AND p.penjual_id = ?
		  )

		ORDER BY pb.id DESC
		LIMIT 1
	`

	err := r.DB.QueryRow(
		query,
		pesananID,
		penjualID,
	).Scan(
		&pembayaran.ID,
		&pembayaran.PesananID,
		&pembayaran.Metode,
		&pembayaran.Status,
		&pembayaran.TanggalPembayaran,
		&pembayaran.CreatedAt,
		&pembayaran.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("data pembayaran tidak ditemukan")
		}

		return nil, fmt.Errorf("gagal mengambil data pembayaran: %w", err)
	}

	return &pembayaran, nil
}

// ============================================================
// DASHBOARD
// ============================================================

// GetDashboardStats mengambil statistik dashboard penjual.
func (r *Repository) GetDashboardStats(
	penjualID int64,
) (map[string]interface{}, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if penjualID <= 0 {
		return nil, errors.New("ID penjual tidak valid")
	}

	stats := make(map[string]interface{})

	// --------------------------------------------------------
	// TOTAL PRODUK
	// --------------------------------------------------------

	var totalProduk int

	err := r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM produk
		WHERE penjual_id = ?
	`, penjualID).Scan(&totalProduk)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung total produk: %w", err)
	}

	stats["total_produk"] = totalProduk

	// --------------------------------------------------------
	// PRODUK AKTIF
	// --------------------------------------------------------

	var produkAktif int

	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM produk
		WHERE penjual_id = ?
		  AND LOWER(TRIM(status)) = 'aktif'
	`, penjualID).Scan(&produkAktif)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung produk aktif: %w", err)
	}

	stats["produk_aktif"] = produkAktif

	// --------------------------------------------------------
	// PRODUK NONAKTIF
	// --------------------------------------------------------

	var produkNonaktif int

	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM produk
		WHERE penjual_id = ?
		  AND LOWER(TRIM(status)) = 'nonaktif'
	`, penjualID).Scan(&produkNonaktif)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung produk nonaktif: %w", err)
	}

	stats["produk_nonaktif"] = produkNonaktif

	// --------------------------------------------------------
	// TOTAL STOK
	// --------------------------------------------------------

	var totalStok int

	err = r.DB.QueryRow(`
		SELECT COALESCE(SUM(stok), 0)
		FROM produk
		WHERE penjual_id = ?
	`, penjualID).Scan(&totalStok)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung total stok: %w", err)
	}

	stats["total_stok"] = totalStok

	// --------------------------------------------------------
	// TOTAL PESANAN
	// --------------------------------------------------------

	var totalPesanan int

	err = r.DB.QueryRow(`
		SELECT COUNT(DISTINCT dp.pesanan_id)
		FROM detail_pesanan dp
		INNER JOIN produk p
			ON p.id = dp.produk_id
		WHERE p.penjual_id = ?
	`, penjualID).Scan(&totalPesanan)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung total pesanan: %w", err)
	}

	stats["total_pesanan"] = totalPesanan

	// --------------------------------------------------------
	// PESANAN DIPROSES
	// --------------------------------------------------------

	var pesananDiproses int

	err = r.DB.QueryRow(`
		SELECT COUNT(DISTINCT dp.pesanan_id)
		FROM detail_pesanan dp
		INNER JOIN produk p
			ON p.id = dp.produk_id
		INNER JOIN pesanan ps
			ON ps.id = dp.pesanan_id
		WHERE p.penjual_id = ?
		  AND LOWER(TRIM(ps.status)) = 'diproses'
	`, penjualID).Scan(&pesananDiproses)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung pesanan diproses: %w", err)
	}

	stats["pesanan_diproses"] = pesananDiproses

	// --------------------------------------------------------
	// PESANAN SELESAI
	// --------------------------------------------------------

	var pesananSelesai int

	err = r.DB.QueryRow(`
		SELECT COUNT(DISTINCT dp.pesanan_id)
		FROM detail_pesanan dp
		INNER JOIN produk p
			ON p.id = dp.produk_id
		INNER JOIN pesanan ps
			ON ps.id = dp.pesanan_id
		WHERE p.penjual_id = ?
		  AND LOWER(TRIM(ps.status)) = 'selesai'
	`, penjualID).Scan(&pesananSelesai)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung pesanan selesai: %w", err)
	}

	stats["pesanan_selesai"] = pesananSelesai

	// --------------------------------------------------------
	// TOTAL PENJUALAN
	// --------------------------------------------------------

	var totalPenjualan float64

	err = r.DB.QueryRow(`
		SELECT COALESCE(SUM(dp.subtotal), 0)
		FROM detail_pesanan dp
		INNER JOIN produk p
			ON p.id = dp.produk_id
		INNER JOIN pesanan ps
			ON ps.id = dp.pesanan_id
		WHERE p.penjual_id = ?
		  AND LOWER(TRIM(ps.status)) IN (
				'dibayar',
				'diproses',
				'dikirim',
				'selesai'
		  )
	`, penjualID).Scan(&totalPenjualan)

	if err != nil {
		return nil, fmt.Errorf("gagal menghitung total penjualan: %w", err)
	}

	stats["total_penjualan"] = totalPenjualan

	return stats, nil
}

// ============================================================
// PRODUK TERLARIS
// ============================================================

// GetProdukTerlaris mengambil produk dengan jumlah penjualan
// terbanyak milik penjual.
func (r *Repository) GetProdukTerlaris(
	penjualID int64,
	limit int,
) ([]Produk, error) {
	if err := r.validateDB(); err != nil {
		return nil, err
	}

	if penjualID <= 0 {
		return nil, errors.New("ID penjual tidak valid")
	}

	if limit <= 0 {
		limit = 5
	}

	// Batasi limit untuk mencegah query yang tidak wajar.
	if limit > 50 {
		limit = 50
	}

	query := fmt.Sprintf(`
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			p.deskripsi,
			p.harga,
			p.stok,
			p.gambar,
			p.status,
			COALESCE(k.nama_kategori, ''),
			p.created_at,
			p.updated_at

		FROM produk p

		LEFT JOIN kategori k
			ON k.id = p.kategori_id

		LEFT JOIN detail_pesanan dp
			ON dp.produk_id = p.id

		WHERE p.penjual_id = ?

		GROUP BY
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			p.deskripsi,
			p.harga,
			p.stok,
			p.gambar,
			p.status,
			k.nama_kategori,
			p.created_at,
			p.updated_at

		ORDER BY
			COALESCE(SUM(dp.jumlah), 0) DESC,
			p.id DESC

		LIMIT %d
	`, limit)

	rows, err := r.DB.Query(query, penjualID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil produk terlaris: %w", err)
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
			return nil, fmt.Errorf("gagal membaca produk terlaris: %w", err)
		}

		produkList = append(produkList, produk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal membaca daftar produk terlaris: %w", err)
	}

	return produkList, nil
}
