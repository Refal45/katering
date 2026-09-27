package admin

import (
	"database/sql"
)

// =============================================================================
// REPOSITORY ADMIN
// =============================================================================

type Repository struct {
	DB *sql.DB
}

// =============================================================================
// DASHBOARD
// =============================================================================

// GetDashboard mengambil data statistik untuk dashboard admin.
func (r *Repository) GetDashboard() (*Dashboard, error) {
	dashboard := &Dashboard{}

	// Total user
	err := r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM users
	`).Scan(&dashboard.TotalUser)

	if err != nil {
		return nil, err
	}

	// Total penjual
	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM users
		WHERE role = 'penjual'
	`).Scan(&dashboard.TotalPenjual)

	if err != nil {
		return nil, err
	}

	// Total pembeli
	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM users
		WHERE role = 'pembeli'
	`).Scan(&dashboard.TotalPembeli)

	if err != nil {
		return nil, err
	}

	// Total produk
	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM produk
	`).Scan(&dashboard.TotalProduk)

	if err != nil {
		return nil, err
	}

	// Total kategori
	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM kategori
	`).Scan(&dashboard.TotalKategori)

	if err != nil {
		return nil, err
	}

	// Total pesanan
	err = r.DB.QueryRow(`
		SELECT COUNT(*)
		FROM pesanan
	`).Scan(&dashboard.TotalPesanan)

	if err != nil {
		return nil, err
	}

	// Total pendapatan
	err = r.DB.QueryRow(`
		SELECT COALESCE(SUM(total_harga), 0)
		FROM pesanan
		WHERE status IN ('dibayar', 'diproses', 'dikirim', 'selesai')
	`).Scan(&dashboard.TotalPendapatan)

	if err != nil {
		return nil, err
	}

	return dashboard, nil
}

// =============================================================================
// USER
// =============================================================================

// GetUsers mengambil semua user.
func (r *Repository) GetUsers() ([]User, error) {
	rows, err := r.DB.Query(`
		SELECT
			id,
			nama,
			email,
			password,
			role,
			created_at,
			updated_at
		FROM users
		ORDER BY id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {
		var user User

		err := rows.Scan(
			&user.ID,
			&user.Nama,
			&user.Email,
			&user.Password,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// GetUsersByFilter mengambil user berdasarkan filter.
func (r *Repository) GetUsersByFilter(filter UserFilter) ([]User, error) {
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
		WHERE 1=1
	`

	args := []interface{}{}

	if filter.KataKunci != "" {
		query += `
			AND (
				nama LIKE ?
				OR email LIKE ?
			)
		`

		keyword := "%" + filter.KataKunci + "%"

		args = append(
			args,
			keyword,
			keyword,
		)
	}

	if filter.Role != "" {
		query += ` AND role = ?`
		args = append(args, filter.Role)
	}

	query += ` ORDER BY id DESC`

	rows, err := r.DB.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {
		var user User

		err := rows.Scan(
			&user.ID,
			&user.Nama,
			&user.Email,
			&user.Password,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}

// GetUserByID mengambil user berdasarkan ID.
func (r *Repository) GetUserByID(id uint64) (*User, error) {
	user := &User{}

	err := r.DB.QueryRow(`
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
	`, id).Scan(
		&user.ID,
		&user.Nama,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return user, nil
}

// DeleteUser menghapus user berdasarkan ID.
func (r *Repository) DeleteUser(id uint64) error {
	_, err := r.DB.Exec(`
		DELETE FROM users
		WHERE id = ?
	`, id)

	return err
}

// UpdateUserRole mengubah role user.
func (r *Repository) UpdateUserRole(id uint64, role string) error {
	_, err := r.DB.Exec(`
		UPDATE users
		SET role = ?
		WHERE id = ?
	`, role, id)

	return err
}

// =============================================================================
// KATEGORI
// =============================================================================

// GetKategori mengambil semua kategori.
func (r *Repository) GetKategori() ([]Kategori, error) {
	rows, err := r.DB.Query(`
		SELECT
			id,
			nama_kategori,
			created_at,
			updated_at
		FROM kategori
		ORDER BY id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var kategori []Kategori

	for rows.Next() {
		var item Kategori

		err := rows.Scan(
			&item.ID,
			&item.NamaKategori,
			&item.CreatedAt,
			&item.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		kategori = append(kategori, item)
	}

	return kategori, rows.Err()
}

// GetKategoriByID mengambil kategori berdasarkan ID.
func (r *Repository) GetKategoriByID(id uint64) (*Kategori, error) {
	kategori := &Kategori{}

	err := r.DB.QueryRow(`
		SELECT
			id,
			nama_kategori,
			created_at,
			updated_at
		FROM kategori
		WHERE id = ?
	`, id).Scan(
		&kategori.ID,
		&kategori.NamaKategori,
		&kategori.CreatedAt,
		&kategori.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return kategori, nil
}

// CreateKategori membuat kategori baru.
func (r *Repository) CreateKategori(nama string) error {
	_, err := r.DB.Exec(`
		INSERT INTO kategori (nama_kategori)
		VALUES (?)
	`, nama)

	return err
}

// UpdateKategori mengubah nama kategori.
func (r *Repository) UpdateKategori(
	id uint64,
	nama string,
) error {
	_, err := r.DB.Exec(`
		UPDATE kategori
		SET nama_kategori = ?
		WHERE id = ?
	`, nama, id)

	return err
}

// DeleteKategori menghapus kategori.
func (r *Repository) DeleteKategori(id uint64) error {
	_, err := r.DB.Exec(`
		DELETE FROM kategori
		WHERE id = ?
	`, id)

	return err
}

// =============================================================================
// PRODUK
// =============================================================================

// GetProduk mengambil semua produk beserta nama penjual dan kategori.
func (r *Repository) GetProduk() ([]Produk, error) {
	rows, err := r.DB.Query(`
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			p.deskripsi,
			p.harga,
			p.stok,
			COALESCE(p.gambar, ''),
			p.status,
			p.created_at,
			p.updated_at,
			COALESCE(u.nama, ''),
			COALESCE(k.nama_kategori, '')
		FROM produk p
		LEFT JOIN users u
			ON u.id = p.penjual_id
		LEFT JOIN kategori k
			ON k.id = p.kategori_id
		ORDER BY p.id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var produk []Produk

	for rows.Next() {
		var item Produk

		err := rows.Scan(
			&item.ID,
			&item.PenjualID,
			&item.KategoriID,
			&item.NamaProduk,
			&item.Deskripsi,
			&item.Harga,
			&item.Stok,
			&item.Gambar,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.NamaPenjual,
			&item.NamaKategori,
		)

		if err != nil {
			return nil, err
		}

		produk = append(produk, item)
	}

	return produk, rows.Err()
}

// GetProdukByID mengambil produk berdasarkan ID.
func (r *Repository) GetProdukByID(id uint64) (*Produk, error) {
	produk := &Produk{}

	err := r.DB.QueryRow(`
		SELECT
			p.id,
			p.penjual_id,
			p.kategori_id,
			p.nama_produk,
			p.deskripsi,
			p.harga,
			p.stok,
			COALESCE(p.gambar, ''),
			p.status,
			p.created_at,
			p.updated_at,
			COALESCE(u.nama, ''),
			COALESCE(k.nama_kategori, '')
		FROM produk p
		LEFT JOIN users u
			ON u.id = p.penjual_id
		LEFT JOIN kategori k
			ON k.id = p.kategori_id
		WHERE p.id = ?
	`, id).Scan(
		&produk.ID,
		&produk.PenjualID,
		&produk.KategoriID,
		&produk.NamaProduk,
		&produk.Deskripsi,
		&produk.Harga,
		&produk.Stok,
		&produk.Gambar,
		&produk.Status,
		&produk.CreatedAt,
		&produk.UpdatedAt,
		&produk.NamaPenjual,
		&produk.NamaKategori,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return produk, nil
}

// DeleteProduk menghapus produk.
func (r *Repository) DeleteProduk(id uint64) error {
	_, err := r.DB.Exec(`
		DELETE FROM produk
		WHERE id = ?
	`, id)

	return err
}

// UpdateStatusProduk mengubah status produk.
func (r *Repository) UpdateStatusProduk(
	id uint64,
	status string,
) error {
	_, err := r.DB.Exec(`
		UPDATE produk
		SET status = ?
		WHERE id = ?
	`, status, id)

	return err
}

// =============================================================================
// PESANAN
// =============================================================================

// GetPesanan mengambil semua pesanan beserta data pembeli.
func (r *Repository) GetPesanan() ([]Pesanan, error) {
	rows, err := r.DB.Query(`
		SELECT
			p.id,
			p.pembeli_id,
			p.total_harga,
			p.status,
			p.alamat_pengiriman,
			COALESCE(p.catatan, ''),
			p.created_at,
			p.updated_at,
			COALESCE(u.nama, ''),
			COALESCE(u.email, '')
		FROM pesanan p
		LEFT JOIN users u
			ON u.id = p.pembeli_id
		ORDER BY p.id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var pesanan []Pesanan

	for rows.Next() {
		var item Pesanan

		err := rows.Scan(
			&item.ID,
			&item.PembeliID,
			&item.TotalHarga,
			&item.Status,
			&item.AlamatPengiriman,
			&item.Catatan,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.NamaPembeli,
			&item.EmailPembeli,
		)

		if err != nil {
			return nil, err
		}

		pesanan = append(pesanan, item)
	}

	return pesanan, rows.Err()
}

// GetPesananByID mengambil satu pesanan.
func (r *Repository) GetPesananByID(id uint64) (*Pesanan, error) {
	pesanan := &Pesanan{}

	err := r.DB.QueryRow(`
		SELECT
			p.id,
			p.pembeli_id,
			p.total_harga,
			p.status,
			p.alamat_pengiriman,
			COALESCE(p.catatan, ''),
			p.created_at,
			p.updated_at,
			COALESCE(u.nama, ''),
			COALESCE(u.email, '')
		FROM pesanan p
		LEFT JOIN users u
			ON u.id = p.pembeli_id
		WHERE p.id = ?
	`, id).Scan(
		&pesanan.ID,
		&pesanan.PembeliID,
		&pesanan.TotalHarga,
		&pesanan.Status,
		&pesanan.AlamatPengiriman,
		&pesanan.Catatan,
		&pesanan.CreatedAt,
		&pesanan.UpdatedAt,
		&pesanan.NamaPembeli,
		&pesanan.EmailPembeli,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return pesanan, nil
}

// GetPesananByFilter mengambil pesanan berdasarkan filter.
func (r *Repository) GetPesananByFilter(
	filter PesananFilter,
) ([]Pesanan, error) {
	query := `
		SELECT
			p.id,
			p.pembeli_id,
			p.total_harga,
			p.status,
			p.alamat_pengiriman,
			COALESCE(p.catatan, ''),
			p.created_at,
			p.updated_at,
			COALESCE(u.nama, ''),
			COALESCE(u.email, '')
		FROM pesanan p
		LEFT JOIN users u
			ON u.id = p.pembeli_id
		WHERE 1=1
	`

	args := []interface{}{}

	if filter.KataKunci != "" {
		query += `
			AND (
				u.nama LIKE ?
				OR u.email LIKE ?
				OR CAST(p.id AS CHAR) LIKE ?
			)
		`

		keyword := "%" + filter.KataKunci + "%"

		args = append(
			args,
			keyword,
			keyword,
			keyword,
		)
	}

	if filter.Status != "" {
		query += ` AND p.status = ?`
		args = append(args, filter.Status)
	}

	query += ` ORDER BY p.id DESC`

	rows, err := r.DB.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var pesanan []Pesanan

	for rows.Next() {
		var item Pesanan

		err := rows.Scan(
			&item.ID,
			&item.PembeliID,
			&item.TotalHarga,
			&item.Status,
			&item.AlamatPengiriman,
			&item.Catatan,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.NamaPembeli,
			&item.EmailPembeli,
		)

		if err != nil {
			return nil, err
		}

		pesanan = append(pesanan, item)
	}

	return pesanan, rows.Err()
}

// UpdateStatusPesanan mengubah status pesanan.
func (r *Repository) UpdateStatusPesanan(
	id uint64,
	status string,
) error {
	_, err := r.DB.Exec(`
		UPDATE pesanan
		SET status = ?
		WHERE id = ?
	`, status, id)

	return err
}

// =============================================================================
// DETAIL PESANAN
// =============================================================================

// GetDetailPesanan mengambil detail produk dalam satu pesanan.
func (r *Repository) GetDetailPesanan(
	pesananID uint64,
) ([]DetailPesanan, error) {
	rows, err := r.DB.Query(`
		SELECT
			d.id,
			d.pesanan_id,
			d.produk_id,
			d.jumlah,
			d.harga,
			d.subtotal,
			COALESCE(p.nama_produk, '')
		FROM detail_pesanan d
		LEFT JOIN produk p
			ON p.id = d.produk_id
		WHERE d.pesanan_id = ?
		ORDER BY d.id ASC
	`, pesananID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var detail []DetailPesanan

	for rows.Next() {
		var item DetailPesanan

		err := rows.Scan(
			&item.ID,
			&item.PesananID,
			&item.ProdukID,
			&item.Jumlah,
			&item.Harga,
			&item.Subtotal,
			&item.NamaProduk,
		)

		if err != nil {
			return nil, err
		}

		detail = append(detail, item)
	}

	return detail, rows.Err()
}

// =============================================================================
// PEMBAYARAN
// =============================================================================

// GetPembayaranByPesananID mengambil pembayaran berdasarkan pesanan.
func (r *Repository) GetPembayaranByPesananID(
	pesananID uint64,
) (*Pembayaran, error) {
	pembayaran := &Pembayaran{}

	err := r.DB.QueryRow(`
		SELECT
			id,
			pesanan_id,
			metode,
			status,
			tanggal_pembayaran,
			created_at,
			updated_at
		FROM pembayaran
		WHERE pesanan_id = ?
		ORDER BY id DESC
		LIMIT 1
	`, pesananID).Scan(
		&pembayaran.ID,
		&pembayaran.PesananID,
		&pembayaran.Metode,
		&pembayaran.Status,
		&pembayaran.TanggalPembayaran,
		&pembayaran.CreatedAt,
		&pembayaran.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return pembayaran, nil
}

// UpdateStatusPembayaran mengubah status pembayaran.
func (r *Repository) UpdateStatusPembayaran(
	id uint64,
	status string,
) error {
	_, err := r.DB.Exec(`
		UPDATE pembayaran
		SET
			status = ?,
			tanggal_pembayaran =
				CASE
					WHEN ? = 'berhasil'
					THEN CURRENT_TIMESTAMP
					ELSE tanggal_pembayaran
				END
		WHERE id = ?
	`, status, status, id)

	return err
}

// =============================================================================
// PESANAN DETAIL LENGKAP
// =============================================================================

// GetPesananDetail mengambil:
// - informasi pesanan
// - detail produk
// - informasi pembayaran
func (r *Repository) GetPesananDetail(
	id uint64,
) (*PesananDetail, error) {

	pesanan, err := r.GetPesananByID(id)

	if err != nil {
		return nil, err
	}

	if pesanan == nil {
		return nil, nil
	}

	detail, err := r.GetDetailPesanan(id)

	if err != nil {
		return nil, err
	}

	pembayaran, err := r.GetPembayaranByPesananID(id)

	if err != nil {
		return nil, err
	}

	return &PesananDetail{
		Pesanan:    *pesanan,
		Detail:     detail,
		Pembayaran: pembayaran,
	}, nil
}
