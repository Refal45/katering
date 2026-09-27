package penjual

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// =============================================================================
// HANDLER PENJUAL
// =============================================================================

type Handler struct {
	Repository *Repository
	Templates  *template.Template
}

// =============================================================================
// NEW HANDLER
// =============================================================================

func NewHandler(
	repository *Repository,
	templates *template.Template,
) *Handler {
	return &Handler{
		Repository: repository,
		Templates:  templates,
	}
}

// =============================================================================
// KONSTANTA COOKIE
// =============================================================================

const (
	userIDCookieName   = "user_id"
	userRoleCookieName = "user_role"
)

// =============================================================================
// HELPER — AMBIL ID PENJUAL DARI COOKIE
// =============================================================================

func getPenjualID(r *http.Request) (int64, error) {
	cookie, err := r.Cookie(userIDCookieName)
	if err != nil {
		return 0, err
	}

	value := strings.TrimSpace(cookie.Value)

	if value == "" {
		return 0, strconv.ErrSyntax
	}

	id, err := strconv.ParseInt(value, 10, 64)

	if err != nil || id <= 0 {
		return 0, strconv.ErrSyntax
	}

	return id, nil
}

// =============================================================================
// HELPER — HAPUS COOKIE AUTH
// =============================================================================

func clearPenjualAuthCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     userIDCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     userRoleCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// =============================================================================
// HELPER — CEK LOGIN PENJUAL
// =============================================================================

func (h *Handler) requireLogin(
	w http.ResponseWriter,
	r *http.Request,
) (int64, bool) {

	// -------------------------------------------------------------------------
	// CEK USER ID
	// -------------------------------------------------------------------------

	penjualID, err := getPenjualID(r)

	if err != nil || penjualID <= 0 {
		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return 0, false
	}

	// -------------------------------------------------------------------------
	// CEK ROLE COOKIE
	// -------------------------------------------------------------------------

	roleCookie, err := r.Cookie(userRoleCookieName)

	if err != nil {
		clearPenjualAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return 0, false
	}

	role := strings.ToLower(
		strings.TrimSpace(roleCookie.Value),
	)

	if role != "penjual" {
		clearPenjualAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return 0, false
	}

	// -------------------------------------------------------------------------
	// CEK USER DI DATABASE
	// -------------------------------------------------------------------------

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		clearPenjualAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return 0, false
	}

	// -------------------------------------------------------------------------
	// CEK ROLE DATABASE
	// -------------------------------------------------------------------------

	databaseRole := strings.ToLower(
		strings.TrimSpace(penjualData.Role),
	)

	if databaseRole != "penjual" {
		clearPenjualAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return 0, false
	}

	return penjualID, true
}

// =============================================================================
// HELPER — RENDER TEMPLATE
// =============================================================================

func (h *Handler) render(
	w http.ResponseWriter,
	name string,
	data interface{},
) {
	w.Header().Set(
		"Content-Type",
		"text/html; charset=utf-8",
	)

	if h.Templates == nil {
		http.Error(
			w,
			"Template penjual belum diinisialisasi.",
			http.StatusInternalServerError,
		)

		return
	}

	tmpl := h.Templates.Lookup(name)

	if tmpl == nil {
		http.Error(
			w,
			"Template penjual tidak ditemukan: "+name,
			http.StatusInternalServerError,
		)

		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(
			w,
			"Template error: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}
}

// =============================================================================
// HELPER — PARSE ID
// =============================================================================

func parseID(
	r *http.Request,
	key string,
) (int64, error) {

	value := strings.TrimSpace(
		r.URL.Query().Get(key),
	)

	if value == "" {
		return 0, strconv.ErrSyntax
	}

	id, err := strconv.ParseInt(
		value,
		10,
		64,
	)

	if err != nil || id <= 0 {
		return 0, strconv.ErrSyntax
	}

	return id, nil
}

// =============================================================================
// HELPER — AMBIL INT DARI STATS
// =============================================================================

func getStatInt(
	stats map[string]interface{},
	key string,
) int {
	if stats == nil {
		return 0
	}

	value, exists := stats[key]

	if !exists || value == nil {
		return 0
	}

	switch v := value.(type) {

	case int:
		return v

	case int8:
		return int(v)

	case int16:
		return int(v)

	case int32:
		return int(v)

	case int64:
		return int(v)

	case uint:
		return int(v)

	case uint8:
		return int(v)

	case uint16:
		return int(v)

	case uint32:
		return int(v)

	case uint64:
		return int(v)

	case float32:
		return int(v)

	case float64:
		return int(v)

	default:
		return 0
	}
}

// =============================================================================
// HELPER — AMBIL FLOAT DARI STATS
// =============================================================================

func getStatFloat(
	stats map[string]interface{},
	key string,
) float64 {
	if stats == nil {
		return 0
	}

	value, exists := stats[key]

	if !exists || value == nil {
		return 0
	}

	switch v := value.(type) {

	case float64:
		return v

	case float32:
		return float64(v)

	case int:
		return float64(v)

	case int8:
		return float64(v)

	case int16:
		return float64(v)

	case int32:
		return float64(v)

	case int64:
		return float64(v)

	case uint:
		return float64(v)

	case uint8:
		return float64(v)

	case uint16:
		return float64(v)

	case uint32:
		return float64(v)

	case uint64:
		return float64(v)

	default:
		return 0
	}
}

// =============================================================================
// DATA TEMPLATE — DASHBOARD
// =============================================================================

type DashboardData struct {

	// -------------------------------------------------------------------------
	// DATA PENJUAL
	// -------------------------------------------------------------------------

	Penjual *Penjual

	// -------------------------------------------------------------------------
	// DATA ASLI DARI REPOSITORY
	// -------------------------------------------------------------------------

	Stats map[string]interface{}

	// -------------------------------------------------------------------------
	// PRODUK TERLARIS
	// -------------------------------------------------------------------------

	ProdukTerlaris []Produk

	// -------------------------------------------------------------------------
	// STATISTIK PRODUK
	// -------------------------------------------------------------------------

	TotalProduk    int
	ProdukAktif    int
	ProdukNonaktif int
	TotalStok      int

	// -------------------------------------------------------------------------
	// STATISTIK PESANAN
	// -------------------------------------------------------------------------

	TotalPesanan    int
	PesananDiproses int
	PesananSelesai  int

	// -------------------------------------------------------------------------
	// PENJUALAN
	// -------------------------------------------------------------------------

	TotalPenjualan float64
}

// =============================================================================
// DATA TEMPLATE — PRODUK
// =============================================================================

type ProdukData struct {
	Penjual  *Penjual
	Produk   []Produk
	Kategori []Kategori
	Error    string
	Success  string
}

// =============================================================================
// DATA TEMPLATE — KATEGORI
// =============================================================================

type KategoriData struct {
	Penjual  *Penjual
	Kategori []Kategori
	Error    string
	Success  string
}

// =============================================================================
// DATA TEMPLATE — PESANAN
// =============================================================================

type PesananData struct {
	Penjual *Penjual
	Pesanan []ProdukPesanan
	Error   string
	Success string
}

// =============================================================================
// DATA TEMPLATE — DETAIL PESANAN
// =============================================================================

type DetailPesananData struct {
	Penjual    *Penjual
	Pesanan    []ProdukPesanan
	Pembayaran *Pembayaran
	Error      string
	Success    string
}

// =============================================================================
// DATA TEMPLATE — PENJUALAN
// =============================================================================

type PenjualanData struct {
	Penjual        *Penjual
	Pesanan        []ProdukPesanan
	TotalPenjualan float64
	Error          string
}

// =============================================================================
// DATA TEMPLATE — PROFIL
// =============================================================================

type ProfilData struct {
	Penjual *Penjual
	Error   string
	Success string
}

// =============================================================================
// DATA TEMPLATE — LOGOUT
// =============================================================================
//
// Data yang dikirim ke templates/penjual/logout.html.
//
// Template hanya butuh nama penjual (opsional) untuk ditampilkan pada
// halaman konfirmasi logout.
//
// =============================================================================

type LogoutData struct {
	Penjual *Penjual
}

// =============================================================================
// BERANDA / DASHBOARD PENJUAL
// =============================================================================
//
// GET /penjual
//
// Template:
// templates/penjual/beranda.html
//
// =============================================================================

func (h *Handler) Beranda(
	w http.ResponseWriter,
	r *http.Request,
) {

	// -------------------------------------------------------------------------
	// HANYA GET
	// -------------------------------------------------------------------------

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	// -------------------------------------------------------------------------
	// CEK LOGIN PENJUAL
	// -------------------------------------------------------------------------

	penjualID, ok := h.requireLogin(
		w,
		r,
	)

	if !ok {
		return
	}

	// -------------------------------------------------------------------------
	// CEK REPOSITORY
	// -------------------------------------------------------------------------

	if h.Repository == nil {
		http.Error(
			w,
			"Repository penjual belum diinisialisasi.",
			http.StatusInternalServerError,
		)

		return
	}

	// -------------------------------------------------------------------------
	// AMBIL DATA PENJUAL
	// -------------------------------------------------------------------------

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil data penjual.",
			http.StatusInternalServerError,
		)

		return
	}

	// -------------------------------------------------------------------------
	// AMBIL STATISTIK DASHBOARD
	// -------------------------------------------------------------------------

	stats, err := h.Repository.GetDashboardStats(
		penjualID,
	)

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil statistik dashboard: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	// -------------------------------------------------------------------------
	// AMBIL PRODUK TERLARIS
	// -------------------------------------------------------------------------

	produkTerlaris, err := h.Repository.GetProdukTerlaris(
		penjualID,
		5,
	)

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil produk terlaris: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	// -------------------------------------------------------------------------
	// KONVERSI STATS REPOSITORY KE FIELD DASHBOARD
	// -------------------------------------------------------------------------

	totalProduk := getStatInt(
		stats,
		"total_produk",
	)

	produkAktif := getStatInt(
		stats,
		"produk_aktif",
	)

	produkNonaktif := getStatInt(
		stats,
		"produk_nonaktif",
	)

	totalStok := getStatInt(
		stats,
		"total_stok",
	)

	totalPesanan := getStatInt(
		stats,
		"total_pesanan",
	)

	pesananDiproses := getStatInt(
		stats,
		"pesanan_diproses",
	)

	pesananSelesai := getStatInt(
		stats,
		"pesanan_selesai",
	)

	totalPenjualan := getStatFloat(
		stats,
		"total_penjualan",
	)

	// -------------------------------------------------------------------------
	// DATA DASHBOARD
	// -------------------------------------------------------------------------

	data := DashboardData{
		Penjual:        penjualData,
		Stats:          stats,
		ProdukTerlaris: produkTerlaris,

		TotalProduk:    totalProduk,
		ProdukAktif:    produkAktif,
		ProdukNonaktif: produkNonaktif,
		TotalStok:      totalStok,

		TotalPesanan:    totalPesanan,
		PesananDiproses: pesananDiproses,
		PesananSelesai:  pesananSelesai,

		TotalPenjualan: totalPenjualan,
	}

	// -------------------------------------------------------------------------
	// RENDER DASHBOARD PENJUAL
	// -------------------------------------------------------------------------

	h.render(
		w,
		"beranda.html",
		data,
	)
}

// =============================================================================
// PRODUK SAYA
// =============================================================================

func (h *Handler) Produk(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil data penjual.",
			http.StatusInternalServerError,
		)

		return
	}

	produk, err := h.Repository.GetProdukByPenjual(
		penjualID,
	)

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil produk.",
			http.StatusInternalServerError,
		)

		return
	}

	kategori, err := h.Repository.GetKategori()

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil kategori.",
			http.StatusInternalServerError,
		)

		return
	}

	data := ProdukData{
		Penjual:  penjualData,
		Produk:   produk,
		Kategori: kategori,
		Error:    "",
		Success:  r.URL.Query().Get("success"),
	}

	h.render(
		w,
		"produk.html",
		data,
	)
}

// =============================================================================
// TAMBAH PRODUK
// =============================================================================

func (h *Handler) TambahProduk(
	w http.ResponseWriter,
	r *http.Request,
) {

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	if r.Method != http.MethodPost {
		http.Redirect(
			w,
			r,
			"/penjual/produk",
			http.StatusSeeOther,
		)

		return
	}

	if err := r.ParseMultipartForm(
		10 << 20,
	); err != nil {

		http.Error(
			w,
			"Form tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	kategoriID, err := strconv.ParseInt(
		strings.TrimSpace(
			r.FormValue("kategori_id"),
		),
		10,
		64,
	)

	if err != nil || kategoriID <= 0 {
		http.Error(
			w,
			"Kategori tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	harga, err := strconv.ParseFloat(
		strings.TrimSpace(
			r.FormValue("harga"),
		),
		64,
	)

	if err != nil || harga < 0 {
		http.Error(
			w,
			"Harga tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	stok, err := strconv.Atoi(
		strings.TrimSpace(
			r.FormValue("stok"),
		),
	)

	if err != nil || stok < 0 {
		http.Error(
			w,
			"Stok tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	namaProduk := strings.TrimSpace(
		r.FormValue("nama_produk"),
	)

	if namaProduk == "" {
		http.Error(
			w,
			"Nama produk wajib diisi.",
			http.StatusBadRequest,
		)

		return
	}

	deskripsi := strings.TrimSpace(
		r.FormValue("deskripsi"),
	)

	gambar := strings.TrimSpace(
		r.FormValue("gambar"),
	)

	status := strings.ToLower(
		strings.TrimSpace(
			r.FormValue("status"),
		),
	)

	if status == "" {
		status = "aktif"
	}

	if status != "aktif" &&
		status != "nonaktif" {

		http.Error(
			w,
			"Status produk tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	produk := &Produk{
		PenjualID:  penjualID,
		KategoriID: kategoriID,
		NamaProduk: namaProduk,
		Deskripsi:  &deskripsi,
		Harga:      harga,
		Stok:       stok,
		Gambar:     &gambar,
		Status:     status,
	}

	if err := h.Repository.CreateProduk(
		produk,
	); err != nil {

		http.Error(
			w,
			"Gagal menambahkan produk: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	http.Redirect(
		w,
		r,
		"/penjual/produk?success=Produk%20berhasil%20ditambahkan",
		http.StatusSeeOther,
	)
}

// =============================================================================
// HAPUS PRODUK
// =============================================================================

func (h *Handler) HapusProduk(
	w http.ResponseWriter,
	r *http.Request,
) {

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	if r.Method != http.MethodPost &&
		r.Method != http.MethodGet {

		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	produkID, err := parseID(
		r,
		"id",
	)

	if err != nil {
		http.Error(
			w,
			"ID produk tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	if err := h.Repository.DeleteProduk(
		produkID,
		penjualID,
	); err != nil {

		http.Error(
			w,
			"Gagal menghapus produk: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	http.Redirect(
		w,
		r,
		"/penjual/produk?success=Produk%20berhasil%20dihapus",
		http.StatusSeeOther,
	)
}

// =============================================================================
// TOGGLE PRODUK
// =============================================================================

func (h *Handler) ToggleProduk(
	w http.ResponseWriter,
	r *http.Request,
) {

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	produkID, err := parseID(
		r,
		"id",
	)

	if err != nil {
		http.Error(
			w,
			"ID produk tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	status := strings.ToLower(
		strings.TrimSpace(
			r.FormValue("status"),
		),
	)

	if status != "aktif" &&
		status != "nonaktif" {

		http.Error(
			w,
			"Status tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	if err := h.Repository.UpdateStatusProduk(
		produkID,
		penjualID,
		status,
	); err != nil {

		http.Error(
			w,
			"Gagal mengubah status produk: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	http.Redirect(
		w,
		r,
		"/penjual/produk?success=Status%20produk%20berhasil%20diubah",
		http.StatusSeeOther,
	)
}

// =============================================================================
// KATEGORI
// =============================================================================

func (h *Handler) Kategori(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil data penjual.",
			http.StatusInternalServerError,
		)

		return
	}

	kategori, err := h.Repository.GetKategori()

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil kategori.",
			http.StatusInternalServerError,
		)

		return
	}

	data := KategoriData{
		Penjual:  penjualData,
		Kategori: kategori,
		Error:    "",
		Success:  r.URL.Query().Get("success"),
	}

	h.render(
		w,
		"kategori.html",
		data,
	)
}

// =============================================================================
// PESANAN
// =============================================================================

func (h *Handler) Pesanan(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil data penjual.",
			http.StatusInternalServerError,
		)

		return
	}

	pesanan, err := h.Repository.GetPesananByPenjual(
		penjualID,
	)

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil pesanan.",
			http.StatusInternalServerError,
		)

		return
	}

	data := PesananData{
		Penjual: penjualData,
		Pesanan: pesanan,
		Error:   "",
		Success: r.URL.Query().Get("success"),
	}

	h.render(
		w,
		"pesanan.html",
		data,
	)
}

// =============================================================================
// DETAIL PESANAN
// =============================================================================

func (h *Handler) DetailPesanan(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	pesananID, err := parseID(
		r,
		"id",
	)

	if err != nil {
		http.Error(
			w,
			"ID pesanan tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil data penjual.",
			http.StatusInternalServerError,
		)

		return
	}

	pesanan, err := h.Repository.GetPesananDetailByID(
		pesananID,
		penjualID,
	)

	if err != nil {
		http.Error(
			w,
			"Pesanan tidak ditemukan.",
			http.StatusNotFound,
		)

		return
	}

	pembayaran, _ := h.Repository.GetPembayaranByPesanan(
		pesananID,
		penjualID,
	)

	data := DetailPesananData{
		Penjual:    penjualData,
		Pesanan:    pesanan,
		Pembayaran: pembayaran,
		Error:      "",
		Success:    r.URL.Query().Get("success"),
	}

	h.render(
		w,
		"detail-pesanan.html",
		data,
	)
}

// =============================================================================
// UPDATE STATUS PESANAN
// =============================================================================

func (h *Handler) UpdateStatusPesanan(
	w http.ResponseWriter,
	r *http.Request,
) {

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	pesananID, err := parseID(
		r,
		"id",
	)

	if err != nil {
		http.Error(
			w,
			"ID pesanan tidak valid.",
			http.StatusBadRequest,
		)

		return
	}

	status := strings.ToLower(
		strings.TrimSpace(
			r.FormValue("status"),
		),
	)

	if status == "" {
		http.Error(
			w,
			"Status pesanan wajib diisi.",
			http.StatusBadRequest,
		)

		return
	}

	if err := h.Repository.UpdateStatusPesanan(
		pesananID,
		penjualID,
		status,
	); err != nil {

		http.Error(
			w,
			"Gagal mengubah status pesanan: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	http.Redirect(
		w,
		r,
		"/penjual/pesanan/detail?id="+
			strconv.FormatInt(
				pesananID,
				10,
			),
		http.StatusSeeOther,
	)
}

// =============================================================================
// PENJUALAN
// =============================================================================

func (h *Handler) Penjualan(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil data penjual.",
			http.StatusInternalServerError,
		)

		return
	}

	pesanan, err := h.Repository.GetPesananByPenjual(
		penjualID,
	)

	if err != nil {
		http.Error(
			w,
			"Gagal mengambil data penjualan.",
			http.StatusInternalServerError,
		)

		return
	}

	var total float64

	for _, item := range pesanan {

		switch strings.ToLower(
			strings.TrimSpace(
				item.StatusPesanan,
			),
		) {

		case "dibayar",
			"diproses",
			"dikirim",
			"selesai":

			total += item.Subtotal
		}
	}

	data := PenjualanData{
		Penjual:        penjualData,
		Pesanan:        pesanan,
		TotalPenjualan: total,
		Error:          "",
	}

	h.render(
		w,
		"penjualan.html",
		data,
	)
}

// =============================================================================
// PROFIL
// =============================================================================

func (h *Handler) Profil(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Gagal mengambil profil.",
			http.StatusInternalServerError,
		)

		return
	}

	data := ProfilData{
		Penjual: penjualData,
		Error:   "",
		Success: r.URL.Query().Get("success"),
	}

	h.render(
		w,
		"profil.html",
		data,
	)
}

// =============================================================================
// UPDATE PROFIL
// =============================================================================

func (h *Handler) UpdateProfil(
	w http.ResponseWriter,
	r *http.Request,
) {

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	nama := strings.TrimSpace(
		r.FormValue("nama"),
	)

	email := strings.TrimSpace(
		r.FormValue("email"),
	)

	if nama == "" || email == "" {
		http.Error(
			w,
			"Nama dan email wajib diisi.",
			http.StatusBadRequest,
		)

		return
	}

	if err := h.Repository.UpdateProfil(
		penjualID,
		nama,
		email,
	); err != nil {

		http.Error(
			w,
			"Gagal memperbarui profil: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	http.Redirect(
		w,
		r,
		"/penjual/profil?success=Profil%20berhasil%20diperbarui",
		http.StatusSeeOther,
	)
}

// =============================================================================
// UPDATE PASSWORD
// =============================================================================

func (h *Handler) UpdatePassword(
	w http.ResponseWriter,
	r *http.Request,
) {

	penjualID, ok := h.requireLogin(w, r)

	if !ok {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	passwordLama := r.FormValue(
		"password_lama",
	)

	passwordBaru := r.FormValue(
		"password_baru",
	)

	konfirmasi := r.FormValue(
		"konfirmasi_password",
	)

	if passwordLama == "" ||
		passwordBaru == "" ||
		konfirmasi == "" {

		http.Error(
			w,
			"Semua password wajib diisi.",
			http.StatusBadRequest,
		)

		return
	}

	if len(passwordBaru) < 6 {
		http.Error(
			w,
			"Password minimal 6 karakter.",
			http.StatusBadRequest,
		)

		return
	}

	if passwordBaru != konfirmasi {
		http.Error(
			w,
			"Konfirmasi password tidak sama.",
			http.StatusBadRequest,
		)

		return
	}

	penjualData, err := h.Repository.GetPenjualByID(
		penjualID,
	)

	if err != nil || penjualData == nil {
		http.Error(
			w,
			"Penjual tidak ditemukan.",
			http.StatusNotFound,
		)

		return
	}

	// -------------------------------------------------------------------------
	// CEK PASSWORD LAMA
	// -------------------------------------------------------------------------

	if err := bcrypt.CompareHashAndPassword(
		[]byte(penjualData.Password),
		[]byte(passwordLama),
	); err != nil {

		http.Error(
			w,
			"Password lama salah.",
			http.StatusBadRequest,
		)

		return
	}

	// -------------------------------------------------------------------------
	// HASH PASSWORD BARU
	// -------------------------------------------------------------------------

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(passwordBaru),
		bcrypt.DefaultCost,
	)

	if err != nil {
		http.Error(
			w,
			"Gagal mengenkripsi password.",
			http.StatusInternalServerError,
		)

		return
	}

	// -------------------------------------------------------------------------
	// UPDATE PASSWORD
	// -------------------------------------------------------------------------

	if err := h.Repository.UpdatePassword(
		penjualID,
		string(hash),
	); err != nil {

		http.Error(
			w,
			"Gagal mengubah password: "+err.Error(),
			http.StatusInternalServerError,
		)

		return
	}

	http.Redirect(
		w,
		r,
		"/penjual/profil?success=Password%20berhasil%20diubah",
		http.StatusSeeOther,
	)
}

// =============================================================================
// LOGOUT
// =============================================================================
//
// GET  /penjual/logout            → render templates/penjual/logout.html
// GET  /penjual/logout?confirm=1  → hapus cookie + JSON {"status":"success"}
// POST /penjual/logout?confirm=1  → hapus cookie + JSON {"status":"success"}
//
// Alur:
//
// 1. User klik tombol "Logout" di navbar.
// 2. Browser membuka /penjual/logout.
// 3. Handler merender logout.html (halaman konfirmasi SweetAlert).
// 4. SweetAlert memanggil fetch("/penjual/logout?confirm=1").
// 5. Handler menghapus cookie, balas JSON {"status":"success"}.
// 6. Frontend redirect ke /login (atau "../auth/login.php" pada HTML
//    yang Anda buat — silakan sesuaikan).
//
// =============================================================================

func (h *Handler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {

	// -------------------------------------------------------------------------
	// VALIDASI METHOD
	// -------------------------------------------------------------------------

	if r.Method != http.MethodGet &&
		r.Method != http.MethodPost {

		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	// -------------------------------------------------------------------------
	// CEK APAKAH INI REQUEST KONFIRMASI (dari fetch JavaScript)
	// -------------------------------------------------------------------------

	confirm := strings.TrimSpace(
		r.URL.Query().Get("confirm"),
	)

	isConfirmRequest := confirm == "1" ||
		strings.EqualFold(confirm, "true")

	if isConfirmRequest {

		// ---------------------------------------------------------------------
		// HAPUS COOKIE AUTH
		// ---------------------------------------------------------------------

		clearPenjualAuthCookies(w)

		// ---------------------------------------------------------------------
		// BALAS JSON
		// ---------------------------------------------------------------------
		// Format ini harus cocok dengan yang diharapkan logout.html:
		//
		//   data.status === 'success'
		//
		// ---------------------------------------------------------------------

		w.Header().Set(
			"Content-Type",
			"application/json; charset=utf-8",
		)

		w.WriteHeader(http.StatusOK)

		_ = json.NewEncoder(w).Encode(
			map[string]interface{}{
				"status":  "success",
				"message": "Logout berhasil",
			},
		)

		return
	}

	// -------------------------------------------------------------------------
	// MODE HALAMAN KONFIRMASI
	// -------------------------------------------------------------------------
	// Pastikan user memang penjual yang sudah login. Kalau belum login,
	// langsung tendang ke /login agar tidak ada halaman konfirmasi
	// untuk user yang tidak valid.
	// -------------------------------------------------------------------------

	penjualID, err := getPenjualID(r)

	if err != nil || penjualID <= 0 {
		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return
	}

	roleCookie, err := r.Cookie(userRoleCookieName)

	if err != nil ||
		strings.ToLower(
			strings.TrimSpace(roleCookie.Value),
		) != "penjual" {

		clearPenjualAuthCookies(w)

		http.Redirect(
			w,
			r,
			"/login",
			http.StatusSeeOther,
		)

		return
	}

	// -------------------------------------------------------------------------
	// AMBIL DATA PENJUAL (opsional, untuk ditampilkan di template)
	// -------------------------------------------------------------------------

	var penjualData *Penjual

	if h.Repository != nil {
		if data, err := h.Repository.GetPenjualByID(
			penjualID,
		); err == nil {
			penjualData = data
		}
	}

	// -------------------------------------------------------------------------
	// RENDER TEMPLATE templates/penjual/logout.html
	// -------------------------------------------------------------------------

	data := LogoutData{
		Penjual: penjualData,
	}

	h.render(
		w,
		"logout.html",
		data,
	)
}
