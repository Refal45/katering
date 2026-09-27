package pembeli

import "database/sql"

// Repository mengelola akses data untuk fitur pembeli.
type Repository struct {
	DB *sql.DB
}
