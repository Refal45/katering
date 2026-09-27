package auth

import (
	"database/sql"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// =============================================================================
// GetUserByEmail
// =============================================================================
func (r *Repository) GetUserByEmail(email string) (*User, error) {
	if r.DB == nil {
		return nil, errors.New("database belum diinisialisasi")
	}

	email = strings.TrimSpace(email)
	if email == "" {
		return nil, errors.New("email tidak boleh kosong")
	}

	query := `
		SELECT id, nama, email, password, role, created_at, updated_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`

	user := &User{}
	err := r.DB.QueryRow(query, email).Scan(
		&user.ID,
		&user.Nama,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil
}

// =============================================================================
// GetUserByID
// =============================================================================
func (r *Repository) GetUserByID(id uint64) (*User, error) {
	if r.DB == nil {
		return nil, errors.New("database belum diinisialisasi")
	}
	if id == 0 {
		return nil, errors.New("ID user tidak valid")
	}

	query := `
		SELECT id, nama, email, password, role, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1
	`

	user := &User{}
	err := r.DB.QueryRow(query, id).Scan(
		&user.ID,
		&user.Nama,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil
}

// =============================================================================
// CreateUser
//
// Role diterima dari handler. Fallback default pembeli HANYA dipakai
// jika user.Role benar-benar kosong (jaga-jaga, bukan override).
// =============================================================================
func (r *Repository) CreateUser(user *User) error {
	if r.DB == nil {
		return errors.New("database belum diinisialisasi")
	}
	if user == nil {
		return errors.New("data user tidak boleh nil")
	}

	user.Nama = strings.TrimSpace(user.Nama)
	user.Email = strings.TrimSpace(user.Email)

	if user.Nama == "" {
		return errors.New("nama wajib diisi")
	}
	if user.Email == "" {
		return errors.New("email wajib diisi")
	}
	if user.Password == "" {
		return errors.New("password wajib diisi")
	}

	// Fallback defensif: hanya jika role kosong.
	// Handler sudah memvalidasi role sebelum memanggil CreateUser.
	if user.Role == "" {
		user.Role = RolePembeli
	}

	if !ValidRole(user.Role) {
		return errors.New("role user tidak valid")
	}

	// Cek email duplikat
	existingUser, err := r.GetUserByEmail(user.Email)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return errors.New("email sudah terdaftar")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO users (nama, email, password, role)
		VALUES (?, ?, ?, ?)
	`

	result, err := r.DB.Exec(
		query,
		user.Nama,
		user.Email,
		string(hashedPassword),
		user.Role, // ← nilai dari handler (bisa "pembeli" atau "penjual")
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint64(id)
	user.Password = string(hashedPassword)

	// Ambil data lengkap (created_at, updated_at)
	createdUser, err := r.GetUserByID(user.ID)
	if err != nil {
		return err
	}
	if createdUser != nil {
		*user = *createdUser
	}

	return nil
}

// =============================================================================
// UpdateUser / UpdatePassword / CheckPassword / DeleteUser
// =============================================================================
func (r *Repository) UpdateUser(user *User) error {
	if r.DB == nil {
		return errors.New("database belum diinisialisasi")
	}
	if user == nil {
		return errors.New("data user tidak boleh nil")
	}
	if user.ID == 0 {
		return errors.New("ID user tidak valid")
	}

	user.Nama = strings.TrimSpace(user.Nama)
	user.Email = strings.TrimSpace(user.Email)

	if user.Nama == "" {
		return errors.New("nama wajib diisi")
	}
	if user.Email == "" {
		return errors.New("email wajib diisi")
	}
	if user.Role == "" {
		user.Role = RolePembeli
	}
	if !ValidRole(user.Role) {
		return errors.New("role user tidak valid")
	}

	query := `
		UPDATE users
		SET nama = ?, email = ?, role = ?
		WHERE id = ?
	`
	_, err := r.DB.Exec(query, user.Nama, user.Email, user.Role, user.ID)
	return err
}

func (r *Repository) UpdatePassword(userID uint64, newPassword string) error {
	if r.DB == nil {
		return errors.New("database belum diinisialisasi")
	}
	if userID == 0 {
		return errors.New("ID user tidak valid")
	}
	if newPassword == "" {
		return errors.New("password tidak boleh kosong")
	}
	if len(newPassword) < 6 {
		return errors.New("password minimal 6 karakter")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	query := `UPDATE users SET password = ? WHERE id = ?`
	_, err = r.DB.Exec(query, string(hashedPassword), userID)
	return err
}

func CheckPassword(hashedPassword string, password string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)
	return err == nil
}

func (r *Repository) DeleteUser(id uint64) error {
	if r.DB == nil {
		return errors.New("database belum diinisialisasi")
	}
	if id == 0 {
		return errors.New("ID user tidak valid")
	}
	_, err := r.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}
