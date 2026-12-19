package publik

import (
	"database/sql"
	"fmt"
	"strconv"
)

// Repository mengelola pengambilan data untuk halaman publik.
type Repository struct {
	db *sql.DB
}

// NewRepository membuat repository publik.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

// PublicInstitution berisi informasi lembaga pembiayaan
// yang boleh ditampilkan kepada pengunjung.
type PublicInstitution struct {
	ID              int64
	Name            string
	InstitutionType string
	Description     string
	MinAmount       string
	MaxAmount       string
	MinTenorMonths  int64
	MaxTenorMonths  int64
	LogoPath        string
}

// GetPublicStatistics mengambil statistik umum DapurDana.
func (r *Repository) GetPublicStatistics() ([]Statistic, error) {
	query := `
		SELECT
			(SELECT COUNT(*)
			 FROM businesses
			 WHERE status = 'aktif') AS total_businesses,

			(SELECT COUNT(*)
			 FROM financing_institutions
			 WHERE is_active = 1) AS total_institutions,

			(SELECT COUNT(*)
			 FROM orders
			 WHERE deleted_at IS NULL
			   AND status IN ('baru', 'diproses', 'selesai')) AS total_orders,

			(SELECT COUNT(*)
			 FROM transactions
			 WHERE status = 'aktif') AS total_transactions
	`

	var businesses int64
	var institutions int64
	var orders int64
	var transactions int64

	err := r.db.QueryRow(query).Scan(
		&businesses,
		&institutions,
		&orders,
		&transactions,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil statistik publik: %w", err)
	}

	statistics := []Statistic{
		{
			Value: strconv.FormatInt(businesses, 10),
			Label: "Usaha Katering Aktif",
		},
		{
			Value: strconv.FormatInt(institutions, 10),
			Label: "Lembaga Pembiayaan",
		},
		{
			Value: strconv.FormatInt(orders, 10),
			Label: "Pesanan Tercatat",
		},
		{
			Value: strconv.FormatInt(transactions, 10),
			Label: "Transaksi Tercatat",
		},
	}

	return statistics, nil
}

// GetActiveInstitutions mengambil daftar lembaga pembiayaan aktif.
func (r *Repository) GetActiveInstitutions(limit int) ([]PublicInstitution, error) {
	if limit <= 0 {
		limit = 6
	}

	if limit > 20 {
		limit = 20
	}

	query := `
		SELECT
			id,
			name,
			COALESCE(institution_type, ''),
			COALESCE(description, ''),
			COALESCE(CAST(min_amount AS CHAR), ''),
			COALESCE(CAST(max_amount AS CHAR), ''),
			COALESCE(min_tenor_months, 0),
			COALESCE(max_tenor_months, 0),
			COALESCE(logo_path, '')
		FROM financing_institutions
		WHERE is_active = 1
		ORDER BY name ASC
		LIMIT ?
	`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil lembaga pembiayaan: %w", err)
	}
	defer rows.Close()

	institutions := make([]PublicInstitution, 0)

	for rows.Next() {
		var institution PublicInstitution

		err := rows.Scan(
			&institution.ID,
			&institution.Name,
			&institution.InstitutionType,
			&institution.Description,
			&institution.MinAmount,
			&institution.MaxAmount,
			&institution.MinTenorMonths,
			&institution.MaxTenorMonths,
			&institution.LogoPath,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal membaca data lembaga: %w", err)
		}

		institutions = append(institutions, institution)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gagal memproses data lembaga: %w", err)
	}

	return institutions, nil
}
