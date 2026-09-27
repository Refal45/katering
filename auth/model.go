package auth

import "time"

// =============================================================================
// Role constants — disimpan persis seperti nilai di database
// (enum users.role: 'admin','penjual','pembeli')
// =============================================================================
const (
	RoleAdmin   = "admin"
	RolePenjual = "penjual"
	RolePembeli = "pembeli"
)

// =============================================================================
// User — merepresentasikan baris tabel `users`
// =============================================================================
type User struct {
	ID        uint64
	Nama      string
	Email     string
	Password  string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// =============================================================================
// ValidRole — cek apakah string role termasuk role yang dikenal sistem
// (dipakai repository — menerima semua role termasuk admin)
// =============================================================================
func ValidRole(role string) bool {
	switch role {
	case RoleAdmin, RolePenjual, RolePembeli:
		return true
	default:
		return false
	}
}

// =============================================================================
// IsPublicRole — role yang boleh dibuat lewat form register publik
//
// Admin TIDAK boleh daftar sendiri lewat form publik.
// =============================================================================
func IsPublicRole(role string) bool {
	return role == RolePenjual || role == RolePembeli
}

// =============================================================================
// IsValidCredentials — sederhana, helper opsional
// =============================================================================
func IsValidCredentials(email, password string) bool {
	return email != "" && password != ""
}
