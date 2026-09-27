package auth

import (
	"html/template"
	"net/http"
	"strings"
)

// =============================================================================
// Handler AUTH
// Login, Register, Logout, Profil
// =============================================================================

type Handler struct {
	Repository *Repository
	Templates  *template.Template
}

// =============================================================================
// LOGIN — GET /login
// =============================================================================

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	successMessage := ""

	if r.URL.Query().Get("success") == "1" {
		successMessage = "Anda berhasil login."
	}

	data := map[string]interface{}{
		"Title":   "Login",
		"Error":   "",
		"Success": successMessage,
	}

	if err := h.Templates.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(
			w,
			"Gagal menampilkan halaman login: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
}

// =============================================================================
// PROSES LOGIN — POST /login/proses
// =============================================================================

func (h *Handler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			"Data form tidak valid.",
			http.StatusBadRequest,
		)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	// -------------------------------------------------------------------------
	// VALIDASI INPUT
	// -------------------------------------------------------------------------

	if email == "" {
		h.renderLoginError(w, "Email wajib diisi.")
		return
	}

	if password == "" {
		h.renderLoginError(w, "Password wajib diisi.")
		return
	}

	// -------------------------------------------------------------------------
	// CARI USER BERDASARKAN EMAIL
	// -------------------------------------------------------------------------

	user, err := h.Repository.GetUserByEmail(email)

	if err != nil {
		h.renderLoginError(w, "Email atau password salah.")
		return
	}

	if user == nil {
		h.renderLoginError(w, "Email atau password salah.")
		return
	}

	// -------------------------------------------------------------------------
	// CEK PASSWORD
	// -------------------------------------------------------------------------

	if !CheckPassword(user.Password, password) {
		h.renderLoginError(w, "Email atau password salah.")
		return
	}

	// -------------------------------------------------------------------------
	// NORMALISASI ROLE
	//
	// Contoh:
	// "penjual"
	// "Penjual"
	// " PENJUAL "
	//
	// semuanya menjadi:
	// "penjual"
	// -------------------------------------------------------------------------

	role := strings.ToLower(
		strings.TrimSpace(user.Role),
	)

	// -------------------------------------------------------------------------
	// VALIDASI ROLE
	// -------------------------------------------------------------------------

	switch role {

	case RoleAdmin:
		// Valid

	case RolePenjual:
		// Valid

	case RolePembeli:
		// Valid

	default:
		clearAuthCookies(w)

		h.renderLoginError(
			w,
			"Role akun tidak valid. Silakan hubungi administrator.",
		)
		return
	}

	// -------------------------------------------------------------------------
	// LOGIN BERHASIL
	// SIMPAN SESSION SEDERHANA MELALUI COOKIE
	// -------------------------------------------------------------------------

	http.SetCookie(w, &http.Cookie{
		Name:     "user_id",
		Value:    stringID(user.ID),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "user_role",
		Value:    role,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// -------------------------------------------------------------------------
	// REDIRECT SESUAI ROLE
	// -------------------------------------------------------------------------

	switch role {

	case RoleAdmin:
		http.Redirect(
			w,
			r,
			"/admin?success=1",
			http.StatusSeeOther,
		)
		return

	case RolePenjual:
		http.Redirect(
			w,
			r,
			"/penjual?success=1",
			http.StatusSeeOther,
		)
		return

	case RolePembeli:
		http.Redirect(
			w,
			r,
			"/pembeli?success=1",
			http.StatusSeeOther,
		)
		return
	}
}

// =============================================================================
// ERROR LOGIN
// =============================================================================

func (h *Handler) renderLoginError(
	w http.ResponseWriter,
	message string,
) {
	data := map[string]interface{}{
		"Title":   "Login",
		"Error":   message,
		"Success": "",
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"login.html",
		data,
	); err != nil {
		http.Error(
			w,
			"Gagal menampilkan halaman login: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
}

// =============================================================================
// REGISTER — GET /register
// =============================================================================

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	successMessage := ""

	if r.URL.Query().Get("success") == "1" {
		successMessage = "Registrasi berhasil! Silakan login untuk melanjutkan."
	}

	data := map[string]interface{}{
		"Title":   "Daftar",
		"Error":   "",
		"Success": successMessage,
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"register.html",
		data,
	); err != nil {
		http.Error(
			w,
			"Gagal menampilkan halaman register: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
}

// =============================================================================
// PROSES REGISTER — POST /register/proses
// =============================================================================

func (h *Handler) RegisterSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			"Data form tidak valid.",
			http.StatusBadRequest,
		)
		return
	}

	// -------------------------------------------------------------------------
	// AMBIL DATA FORM
	// -------------------------------------------------------------------------

	nama := strings.TrimSpace(r.FormValue("nama"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	konfirmasiPassword := r.FormValue("konfirmasi_password")

	role := strings.ToLower(
		strings.TrimSpace(r.FormValue("role")),
	)

	// -------------------------------------------------------------------------
	// VALIDASI ROLE
	// -------------------------------------------------------------------------

	if role == "" {
		h.renderRegisterError(
			w,
			"Role wajib dipilih.",
		)
		return
	}

	switch role {

	case RolePenjual:
		// Valid

	case RolePembeli:
		// Valid

	default:
		h.renderRegisterError(
			w,
			"Role tidak valid. Silakan pilih Pembeli atau Penjual.",
		)
		return
	}

	// -------------------------------------------------------------------------
	// VALIDASI NAMA
	// -------------------------------------------------------------------------

	if nama == "" {
		h.renderRegisterError(
			w,
			"Nama wajib diisi.",
		)
		return
	}

	// -------------------------------------------------------------------------
	// VALIDASI EMAIL
	// -------------------------------------------------------------------------

	if email == "" {
		h.renderRegisterError(
			w,
			"Email wajib diisi.",
		)
		return
	}

	// -------------------------------------------------------------------------
	// VALIDASI PASSWORD
	// -------------------------------------------------------------------------

	if password == "" {
		h.renderRegisterError(
			w,
			"Password wajib diisi.",
		)
		return
	}

	if len(password) < 6 {
		h.renderRegisterError(
			w,
			"Password minimal 6 karakter.",
		)
		return
	}

	if password != konfirmasiPassword {
		h.renderRegisterError(
			w,
			"Konfirmasi password tidak sama.",
		)
		return
	}

	// -------------------------------------------------------------------------
	// CEK EMAIL SUDAH TERDAFTAR ATAU BELUM
	// -------------------------------------------------------------------------

	existingUser, err := h.Repository.GetUserByEmail(email)

	if err == nil && existingUser != nil {
		h.renderRegisterError(
			w,
			"Email sudah terdaftar.",
		)
		return
	}

	// -------------------------------------------------------------------------
	// BUAT USER
	// -------------------------------------------------------------------------

	user := &User{
		Nama:     nama,
		Email:    email,
		Password: password,
		Role:     role,
	}

	// -------------------------------------------------------------------------
	// SIMPAN USER
	// -------------------------------------------------------------------------

	if err := h.Repository.CreateUser(user); err != nil {
		h.renderRegisterError(
			w,
			"Gagal membuat akun: "+err.Error(),
		)
		return
	}

	// -------------------------------------------------------------------------
	// REGISTER BERHASIL
	//
	// TIDAK AUTO LOGIN
	// -------------------------------------------------------------------------

	http.Redirect(
		w,
		r,
		"/register?success=1",
		http.StatusSeeOther,
	)
}

// =============================================================================
// ERROR REGISTER
// =============================================================================

func (h *Handler) renderRegisterError(
	w http.ResponseWriter,
	message string,
) {
	data := map[string]interface{}{
		"Title":   "Daftar",
		"Error":   message,
		"Success": "",
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"register.html",
		data,
	); err != nil {
		http.Error(
			w,
			"Gagal menampilkan halaman register: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
}

// =============================================================================
// LOGOUT — GET /logout atau POST /logout
// =============================================================================

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet &&
		r.Method != http.MethodPost {

		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	clearAuthCookies(w)

	http.Redirect(
		w,
		r,
		"/",
		http.StatusSeeOther,
	)
}

// =============================================================================
// PROFIL — GET /profil
// =============================================================================

func (h *Handler) Profil(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	// -------------------------------------------------------------------------
	// AMBIL USER ID DARI COOKIE
	// -------------------------------------------------------------------------

	cookie, err := r.Cookie("user_id")

	if err != nil || cookie.Value == "" {
		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)
		return
	}

	userID := parseID(cookie.Value)

	if userID <= 0 {
		clearAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)
		return
	}

	// -------------------------------------------------------------------------
	// AMBIL USER DARI DATABASE
	// -------------------------------------------------------------------------

	user, err := h.Repository.GetUserByID(userID)

	if err != nil || user == nil {
		clearAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)
		return
	}

	// -------------------------------------------------------------------------
	// DATA TEMPLATE
	// -------------------------------------------------------------------------

	data := map[string]interface{}{
		"Title": "Profil",
		"User":  user,
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"profil.html",
		data,
	); err != nil {
		http.Error(
			w,
			"Gagal menampilkan profil: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
}

// =============================================================================
// HELPER — HAPUS COOKIE LOGIN
// =============================================================================

func clearAuthCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "user_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "user_role",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// =============================================================================
// HELPER — UBAH ID KE STRING
// =============================================================================

func stringID(id uint64) string {
	const digits = "0123456789"

	if id == 0 {
		return "0"
	}

	var result [20]byte

	i := len(result)

	for id > 0 {
		i--

		result[i] = digits[id%10]

		id /= 10
	}

	return string(result[i:])
}

// =============================================================================
// HELPER — UBAH STRING KE ID
// =============================================================================

func parseID(value string) uint64 {
	value = strings.TrimSpace(value)

	if value == "" {
		return 0
	}

	var id uint64

	for _, char := range value {
		if char < '0' || char > '9' {
			return 0
		}

		id = id*10 + uint64(char-'0')
	}

	return id
}

// =============================================================================
// ROUTES AUTH
// =============================================================================

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/login", h.Login)
	mux.HandleFunc("/login/proses", h.LoginSubmit)

	mux.HandleFunc("/register", h.Register)
	mux.HandleFunc("/register/proses", h.RegisterSubmit)

	mux.HandleFunc("/logout", h.Logout)
	mux.HandleFunc("/profil", h.Profil)
}
