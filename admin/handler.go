package admin

import (
	"html/template"
	"net/http"
	"strconv"
)

// =============================================================================
// HANDLER ADMIN
// =============================================================================

type Handler struct {
	Repository *Repository
	Templates  *template.Template
}

// =============================================================================
// DASHBOARD — GET /admin
// =============================================================================

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	// Pastikan hanya admin yang dapat mengakses
	if !isAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Title": "Dashboard Admin",
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"admin.html",
		data,
	); err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
	}
}

// =============================================================================
// DATA USER — GET /admin/user
// =============================================================================

func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	if !isAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	users, err := h.Repository.GetUsers()

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil data user: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	data := map[string]interface{}{
		"Title": "Data User",
		"Users": users,
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"users.html",
		data,
	); err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
	}
}

// =============================================================================
// HAPUS USER — POST /admin/user/hapus
// =============================================================================

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	if !isAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	idString := r.FormValue("id")

	id, err := strconv.ParseUint(idString, 10, 64)

	if err != nil || id == 0 {
		http.Error(
			w,
			"ID user tidak valid",
			http.StatusBadRequest,
		)
		return
	}

	if err := h.Repository.DeleteUser(id); err != nil {
		http.Error(
			w,
			"Gagal menghapus user: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	http.Redirect(
		w,
		r,
		"/admin/user",
		http.StatusSeeOther,
	)
}

// =============================================================================
// DATA PRODUK — GET /admin/produk
// =============================================================================

func (h *Handler) Produk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	if !isAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	produk, err := h.Repository.GetProduk()

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil data produk: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	data := map[string]interface{}{
		"Title":  "Data Produk",
		"Produk": produk,
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"produk.html",
		data,
	); err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
	}
}

// =============================================================================
// DATA KATEGORI — GET /admin/kategori
// =============================================================================

func (h *Handler) Kategori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)
		return
	}

	if !isAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	kategori, err := h.Repository.GetKategori()

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil data kategori: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	data := map[string]interface{}{
		"Title":    "Data Kategori",
		"Kategori": kategori,
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"kategori.html",
		data,
	); err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
	}
}

// =============================================================================
// LOGOUT ADMIN — GET /admin/logout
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

	clearAdminCookies(w)

	http.Redirect(
		w,
		r,
		"/login",
		http.StatusSeeOther,
	)
}

// =============================================================================
// MIDDLEWARE SEDERHANA — CEK ADMIN
// =============================================================================

func isAdmin(r *http.Request) bool {
	roleCookie, err := r.Cookie("user_role")

	if err != nil {
		return false
	}

	return roleCookie.Value == "admin"
}

// =============================================================================
// HAPUS COOKIE AUTH
// =============================================================================

func clearAdminCookies(w http.ResponseWriter) {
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
// ROUTES ADMIN
// =============================================================================

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/admin", h.Dashboard)

	mux.HandleFunc("/admin/user", h.Users)
	mux.HandleFunc("/admin/user/hapus", h.DeleteUser)

	mux.HandleFunc("/admin/produk", h.Produk)

	mux.HandleFunc("/admin/kategori", h.Kategori)

	mux.HandleFunc("/admin/logout", h.Logout)
}
