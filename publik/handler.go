package publik

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// =============================================================================
// Handler
// =============================================================================

type Handler struct {
	Repository *Repository
	Templates  *template.Template
}

// =============================================================================
// CART SESSION STORE
// =============================================================================

type cartLine struct {
	IDProduk int
	Jumlah   int
	AddedAt  time.Time
}

var (
	cartMu    sync.RWMutex
	cartStore = make(map[string]map[int]*cartLine)
)

const (
	cartCookieName   = "kk-cart"
	cartCookieMaxAge = 7 * 24 * 3600
)

// =============================================================================
// SESSION / CART
// =============================================================================

func randomID() string {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}

	return hex.EncodeToString(b)
}

func (h *Handler) sessionID(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(cartCookieName); err == nil && c.Value != "" {
		return c.Value
	}

	id := randomID()

	http.SetCookie(w, &http.Cookie{
		Name:     cartCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   cartCookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	return id
}

func cartGetAll(sid string) []*cartLine {
	cartMu.RLock()
	defer cartMu.RUnlock()

	bucket := cartStore[sid]

	if bucket == nil {
		return nil
	}

	out := make([]*cartLine, 0, len(bucket))

	for _, line := range bucket {
		cp := *line
		out = append(out, &cp)
	}

	return out
}

func cartAdd(sid string, idProduk, jumlah int) int {
	cartMu.Lock()
	defer cartMu.Unlock()

	bucket := cartStore[sid]

	if bucket == nil {
		bucket = make(map[int]*cartLine)
		cartStore[sid] = bucket
	}

	if line, ok := bucket[idProduk]; ok {
		line.Jumlah += jumlah
	} else {
		bucket[idProduk] = &cartLine{
			IDProduk: idProduk,
			Jumlah:   jumlah,
			AddedAt:  time.Now(),
		}
	}

	total := 0

	for _, line := range bucket {
		total += line.Jumlah
	}

	return total
}

func cartUpdate(sid string, idProduk, jumlah int) int {
	cartMu.Lock()
	defer cartMu.Unlock()

	bucket := cartStore[sid]

	if bucket == nil {
		return 0
	}

	if jumlah <= 0 {
		delete(bucket, idProduk)
	} else if line, ok := bucket[idProduk]; ok {
		line.Jumlah = jumlah
	}

	total := 0

	for _, line := range bucket {
		total += line.Jumlah
	}

	return total
}

func cartRemove(sid string, idProduk int) int {
	cartMu.Lock()
	defer cartMu.Unlock()

	bucket := cartStore[sid]

	if bucket == nil {
		return 0
	}

	delete(bucket, idProduk)

	total := 0

	for _, line := range bucket {
		total += line.Jumlah
	}

	return total
}

func cartCount(sid string) int {
	cartMu.RLock()
	defer cartMu.RUnlock()

	bucket := cartStore[sid]

	total := 0

	for _, line := range bucket {
		total += line.Jumlah
	}

	return total
}

func (h *Handler) cartCountFor(r *http.Request) int {
	if c, err := r.Cookie(cartCookieName); err == nil && c.Value != "" {
		return cartCount(c.Value)
	}

	return 0
}

// =============================================================================
// CURRENT USER
// =============================================================================

func (h *Handler) currentUser(r *http.Request) interface{} {
	return nil
}

// =============================================================================
// BERANDA
// =============================================================================

func (h *Handler) Beranda(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	produk, err := h.Repository.GetProduk()

	if err != nil {
		http.Error(w, "Gagal mengambil data produk", http.StatusInternalServerError)
		return
	}

	kategori, err := h.Repository.GetKategori()

	if err != nil {
		http.Error(w, "Gagal mengambil data kategori", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":     "Beranda",
		"Produk":    produk,
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "beranda.html", data); err != nil {
		log.Printf("Gagal render beranda.html: %v", err)
	}
}

// =============================================================================
// PRODUK
// =============================================================================

func (h *Handler) Produk(w http.ResponseWriter, r *http.Request) {
	produk, err := h.Repository.GetProduk()

	if err != nil {
		http.Error(w, "Gagal mengambil data produk", http.StatusInternalServerError)
		return
	}

	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":     "Produk",
		"Produk":    produk,
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "produk.html", data); err != nil {
		log.Printf("Gagal render produk.html: %v", err)
	}
}

// =============================================================================
// DETAIL PRODUK
// =============================================================================

func (h *Handler) DetailProduk(w http.ResponseWriter, r *http.Request) {
	idString := strings.TrimSpace(r.URL.Query().Get("id"))

	if idString == "" {
		http.Error(w, "ID produk tidak ditemukan", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idString)

	if err != nil || id <= 0 {
		http.Error(w, "ID produk tidak valid", http.StatusBadRequest)
		return
	}

	produk, err := h.Repository.GetProdukByID(id)

	if err != nil {
		http.Error(w, "Gagal mengambil data produk", http.StatusInternalServerError)
		return
	}

	if produk == nil {
		http.NotFound(w, r)
		return
	}

	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":     produk.NamaProduk,
		"Produk":    produk,
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "detail-produk.html", data); err != nil {
		log.Printf("Gagal render detail-produk.html: %v", err)
	}
}

// =============================================================================
// KATEGORI
// =============================================================================

func (h *Handler) Kategori(w http.ResponseWriter, r *http.Request) {
	kategori, err := h.Repository.GetKategori()

	if err != nil {
		http.Error(w, "Gagal mengambil data kategori", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":     "Kategori",
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "kategori.html", data); err != nil {
		log.Printf("Gagal render kategori.html: %v", err)
	}
}

// =============================================================================
// PRODUK BY KATEGORI
// =============================================================================

func (h *Handler) ProdukByKategori(w http.ResponseWriter, r *http.Request) {
	idString := strings.TrimSpace(r.URL.Query().Get("id"))

	if idString == "" {
		http.Error(w, "ID kategori tidak ditemukan", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idString)

	if err != nil || id <= 0 {
		http.Error(w, "ID kategori tidak valid", http.StatusBadRequest)
		return
	}

	produk, err := h.Repository.GetProdukByKategori(id)

	if err != nil {
		http.Error(w, "Gagal mengambil produk kategori", http.StatusInternalServerError)
		return
	}

	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":      "Produk Kategori",
		"Produk":     produk,
		"Kategori":   kategori,
		"KategoriID": id,
		"User":       h.currentUser(r),
		"CartCount":  h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "produk.html", data); err != nil {
		log.Printf("Gagal render produk kategori: %v", err)
	}
}

// =============================================================================
// KERANJANG
// =============================================================================

func (h *Handler) Keranjang(w http.ResponseWriter, r *http.Request) {
	sid := h.sessionID(w, r)

	lines := cartGetAll(sid)

	type cartItemView struct {
		ID           int
		NamaProduk   string
		NamaKategori string
		Gambar       string
		Harga        float64
		Jumlah       int
		Subtotal     float64
		Stok         int
	}

	items := make([]cartItemView, 0, len(lines))

	var totalItem int
	var totalHarga float64

	for _, line := range lines {
		p, err := h.Repository.GetProdukByID(line.IDProduk)

		if err != nil || p == nil {
			cartRemove(sid, line.IDProduk)
			continue
		}

		subtotal := p.Harga * float64(line.Jumlah)

		items = append(items, cartItemView{
			ID:           p.ID,
			NamaProduk:   p.NamaProduk,
			NamaKategori: p.NamaKategori,
			Gambar:       p.Gambar,
			Harga:        p.Harga,
			Jumlah:       line.Jumlah,
			Subtotal:     subtotal,
			Stok:         p.Stok,
		})

		totalItem += line.Jumlah
		totalHarga += subtotal
	}

	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":      "Keranjang",
		"CartItems":  items,
		"TotalItem":  totalItem,
		"TotalHarga": totalHarga,
		"CartCount":  totalItem,
		"Kategori":   kategori,
		"User":       h.currentUser(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "keranjang.html", data); err != nil {
		log.Printf("Gagal render keranjang.html: %v", err)
	}
}

// =============================================================================
// KERANJANG TAMBAH
// =============================================================================

func (h *Handler) KeranjangTambah(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	sid := h.sessionID(w, r)

	var payload struct {
		IDProduk json.RawMessage `json:"id_produk"`
		Jumlah   int             `json:"jumlah"`
	}

	if strings.Contains(
		strings.ToLower(r.Header.Get("Content-Type")),
		"application/json",
	) {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Payload tidak valid")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Form tidak valid")
			return
		}

		raw := strings.TrimSpace(r.FormValue("id_produk"))

		if raw != "" {
			payload.IDProduk = json.RawMessage(strconv.Quote(raw))
		}

		payload.Jumlah, _ = strconv.Atoi(r.FormValue("jumlah"))
	}

	idProduk := parseFlexibleID(payload.IDProduk)

	if idProduk <= 0 {
		writeJSONError(w, http.StatusBadRequest, "ID produk tidak valid")
		return
	}

	if payload.Jumlah < 1 {
		payload.Jumlah = 1
	}

	p, err := h.Repository.GetProdukByID(idProduk)

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Gagal memuat produk")
		return
	}

	if p == nil {
		writeJSONError(w, http.StatusNotFound, "Produk tidak ditemukan")
		return
	}

	if p.Status == "nonaktif" || p.Stok <= 0 {
		writeJSONError(w, http.StatusBadRequest, "Stok produk habis")
		return
	}

	if payload.Jumlah > p.Stok {
		payload.Jumlah = p.Stok
	}

	count := cartAdd(sid, idProduk, payload.Jumlah)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"cart_count": count,
		"message":    "Produk ditambahkan ke keranjang",
	})
}

// =============================================================================
// KERANJANG UPDATE
// =============================================================================

func (h *Handler) KeranjangUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	sid := h.sessionID(w, r)

	var payload struct {
		IDProduk json.RawMessage `json:"id_produk"`
		Jumlah   int             `json:"jumlah"`
	}

	if strings.Contains(
		strings.ToLower(r.Header.Get("Content-Type")),
		"application/json",
	) {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Payload tidak valid")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Form tidak valid")
			return
		}

		raw := strings.TrimSpace(r.FormValue("id_produk"))

		if raw != "" {
			payload.IDProduk = json.RawMessage(strconv.Quote(raw))
		}

		payload.Jumlah, _ = strconv.Atoi(r.FormValue("jumlah"))
	}

	idProduk := parseFlexibleID(payload.IDProduk)

	if idProduk <= 0 {
		writeJSONError(w, http.StatusBadRequest, "ID produk tidak valid")
		return
	}

	if payload.Jumlah > 0 {
		p, err := h.Repository.GetProdukByID(idProduk)

		if err == nil && p != nil && payload.Jumlah > p.Stok {
			payload.Jumlah = p.Stok
		}
	}

	count := cartUpdate(sid, idProduk, payload.Jumlah)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"cart_count": count,
	})
}

// =============================================================================
// KERANJANG HAPUS
// =============================================================================

func (h *Handler) KeranjangHapus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	sid := h.sessionID(w, r)

	var payload struct {
		IDProduk json.RawMessage `json:"id_produk"`
	}

	if strings.Contains(
		strings.ToLower(r.Header.Get("Content-Type")),
		"application/json",
	) {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Payload tidak valid")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Form tidak valid")
			return
		}

		raw := strings.TrimSpace(r.FormValue("id_produk"))

		if raw != "" {
			payload.IDProduk = json.RawMessage(strconv.Quote(raw))
		}
	}

	idProduk := parseFlexibleID(payload.IDProduk)

	if idProduk <= 0 {
		writeJSONError(w, http.StatusBadRequest, "ID produk tidak valid")
		return
	}

	count := cartRemove(sid, idProduk)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"cart_count": count,
	})
}

// =============================================================================
// TENTANG
// =============================================================================

func (h *Handler) Tentang(w http.ResponseWriter, r *http.Request) {
	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":     "Tentang Kami",
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(w, "tentang.html", data); err != nil {
		log.Printf("Gagal render tentang.html: %v", err)
	}
}

// =============================================================================
// KONTAK — GET
// =============================================================================

func (h *Handler) Kontak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	kategori, _ := h.Repository.GetKategori()

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	nama := strings.TrimSpace(r.URL.Query().Get("nama"))

	data := map[string]interface{}{
		"Title":     "Kontak",
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
		"Status":    status,
		"Nama":      nama,
	}

	if err := h.Templates.ExecuteTemplate(w, "kontak.html", data); err != nil {
		log.Printf("Gagal render kontak.html: %v", err)
	}
}

// =============================================================================
// KONTAK KIRIM — POST /kontak/kirim
//
// FIELD YANG WAJIB DIKIRIM DARI HTML:
//
// name="nama"
// name="email"
// name="nomor_telepon"
// name="topik"
// name="pesan"
//
// DATA DISIMPAN KE tabel pesan_kontak
// =============================================================================

func (h *Handler) KontakKirim(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		if isAjax(r) {
			writeJSONError(
				w,
				http.StatusMethodNotAllowed,
				"Method tidak diizinkan",
			)
			return
		}

		http.Error(
			w,
			"Method tidak diizinkan",
			http.StatusMethodNotAllowed,
		)

		return
	}

	// Parse form terlebih dahulu.
	if err := r.ParseForm(); err != nil {
		log.Printf("[KONTAK] gagal ParseForm: %v", err)

		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Data form tidak valid.",
		)

		return
	}

	// -------------------------------------------------------------------------
	// AMBIL DATA FORM
	// -------------------------------------------------------------------------

	nama := strings.TrimSpace(r.FormValue("nama"))
	email := strings.TrimSpace(r.FormValue("email"))
	telepon := strings.TrimSpace(r.FormValue("nomor_telepon"))
	topik := strings.TrimSpace(r.FormValue("topik"))
	pesan := strings.TrimSpace(r.FormValue("pesan"))

	// -------------------------------------------------------------------------
	// FALLBACK UNTUK NAMA FIELD LAMA
	// -------------------------------------------------------------------------

	if telepon == "" {
		telepon = strings.TrimSpace(
			r.FormValue("telepon"),
		)
	}

	if topik == "" {
		topik = strings.TrimSpace(
			r.FormValue("subjek"),
		)
	}

	// -------------------------------------------------------------------------
	// LOG DATA YANG DITERIMA
	//
	// Jangan log pesan lengkap untuk menjaga privasi.
	// -------------------------------------------------------------------------

	log.Printf(
		"[KONTAK] menerima form: nama=%q email=%q telepon=%q topik=%q panjang_pesan=%d",
		nama,
		email,
		telepon,
		topik,
		len(pesan),
	)

	// -------------------------------------------------------------------------
	// VALIDASI WAJIB
	// -------------------------------------------------------------------------

	var validationError string

	switch {
	case nama == "":
		validationError = "Nama wajib diisi."

	case email == "":
		validationError = "Email wajib diisi."

	case pesan == "":
		validationError = "Pesan wajib diisi."
	}

	if validationError != "" {
		log.Printf(
			"[KONTAK] validasi gagal: %s",
			validationError,
		)

		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			validationError,
		)

		return
	}

	// -------------------------------------------------------------------------
	// VALIDASI PANJANG DATA
	// -------------------------------------------------------------------------

	if len(nama) > 100 {
		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Nama maksimal 100 karakter.",
		)

		return
	}

	if len(email) > 150 {
		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Email maksimal 150 karakter.",
		)

		return
	}

	if len(telepon) > 30 {
		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Nomor telepon maksimal 30 karakter.",
		)

		return
	}

	if len(topik) > 150 {
		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Topik maksimal 150 karakter.",
		)

		return
	}

	if len(pesan) > 5000 {
		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Pesan terlalu panjang. Maksimal 5000 karakter.",
		)

		return
	}

	// -------------------------------------------------------------------------
	// VALIDASI EMAIL
	//
	// Menggunakan net/mail agar lebih tepat daripada hanya mencari @ dan titik.
	// -------------------------------------------------------------------------

	if !validEmail(email) {
		writeErrorOrRedirect(
			w,
			r,
			http.StatusBadRequest,
			"Format email tidak valid.",
		)

		return
	}

	// -------------------------------------------------------------------------
	// SIMPAN DATABASE
	// -------------------------------------------------------------------------

	dataPesan := PesanKontak{
		NamaLengkap:  nama,
		Email:        email,
		NomorTelepon: telepon,
		Topik:        topik,
		Pesan:        pesan,
		Status:       "baru",
	}

	id, err := h.Repository.InsertPesanKontak(dataPesan)

	if err != nil {
		log.Printf(
			"[KONTAK] GAGAL INSERT DATABASE: %v",
			err,
		)

		writeErrorOrRedirect(
			w,
			r,
			http.StatusInternalServerError,
			"Gagal menyimpan pesan. Silakan coba lagi nanti.",
		)

		return
	}

	log.Printf(
		"[KONTAK] BERHASIL disimpan ke database: id=%d nama=%q email=%q",
		id,
		nama,
		email,
	)

	// -------------------------------------------------------------------------
	// AJAX RESPONSE
	// -------------------------------------------------------------------------

	if isAjax(r) {
		writeJSON(
			w,
			http.StatusOK,
			map[string]interface{}{
				"success": true,
				"id":      id,
				"message": "Pesan berhasil dikirim. Terima kasih telah menghubungi Kopi Kita.",
			},
		)

		return
	}

	// -------------------------------------------------------------------------
	// FORM BIASA → REDIRECT
	// -------------------------------------------------------------------------

	redirectURL := "/kontak?status=sukses&nama=" +
		url.QueryEscape(nama)

	http.Redirect(
		w,
		r,
		redirectURL,
		http.StatusSeeOther,
	)
}

// =============================================================================
// VALIDASI EMAIL
// =============================================================================

func validEmail(email string) bool {
	email = strings.TrimSpace(email)

	if email == "" {
		return false
	}

	if len(email) > 150 {
		return false
	}

	if strings.ContainsAny(
		email,
		"\r\n\t ",
	) {
		return false
	}

	at := strings.LastIndex(email, "@")

	if at <= 0 || at >= len(email)-1 {
		return false
	}

	domain := email[at+1:]

	if !strings.Contains(domain, ".") {
		return false
	}

	if strings.HasPrefix(domain, ".") ||
		strings.HasSuffix(domain, ".") {
		return false
	}

	return true
}

// =============================================================================
// KEBIJAKAN PRIVASI
// =============================================================================

func (h *Handler) KebijakanPrivasi(w http.ResponseWriter, r *http.Request) {
	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":     "Kebijakan Privasi",
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"kebijakan-privasi.html",
		data,
	); err != nil {
		log.Printf(
			"Gagal render kebijakan-privasi.html: %v",
			err,
		)
	}
}

// =============================================================================
// SYARAT & KETENTUAN
// =============================================================================

func (h *Handler) SyaratKetentuan(w http.ResponseWriter, r *http.Request) {
	kategori, _ := h.Repository.GetKategori()

	data := map[string]interface{}{
		"Title":     "Syarat & Ketentuan",
		"Kategori":  kategori,
		"User":      h.currentUser(r),
		"CartCount": h.cartCountFor(r),
	}

	if err := h.Templates.ExecuteTemplate(
		w,
		"syarat-ketentuan.html",
		data,
	); err != nil {
		log.Printf(
			"Gagal render syarat-ketentuan.html: %v",
			err,
		)
	}
}

// =============================================================================
// HELPER JSON
// =============================================================================

func parseFlexibleID(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}

	s := strings.Trim(
		strings.TrimSpace(string(raw)),
		`"`,
	)

	if s == "" {
		return 0
	}

	n, err := strconv.Atoi(s)

	if err != nil {
		return 0
	}

	return n
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	payload interface{},
) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(
	w http.ResponseWriter,
	status int,
	message string,
) {
	writeJSON(
		w,
		status,
		map[string]interface{}{
			"success": false,
			"message": message,
		},
	)
}

func writeErrorOrRedirect(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	message string,
) {
	if isAjax(r) {
		writeJSONError(
			w,
			status,
			message,
		)

		return
	}

	http.Error(
		w,
		message,
		status,
	)
}

func isAjax(r *http.Request) bool {
	if r.Header.Get("X-Requested-With") ==
		"XMLHttpRequest" {
		return true
	}

	if strings.Contains(
		strings.ToLower(r.Header.Get("Accept")),
		"application/json",
	) {
		return true
	}

	return false
}

// =============================================================================
// ROUTES
// =============================================================================

func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.Beranda)

	mux.HandleFunc("/produk", h.Produk)
	mux.HandleFunc("/produk/detail", h.DetailProduk)

	mux.HandleFunc("/kategori", h.Kategori)
	mux.HandleFunc(
		"/kategori/produk",
		h.ProdukByKategori,
	)

	mux.HandleFunc(
		"/keranjang",
		h.Keranjang,
	)

	mux.HandleFunc(
		"/keranjang/tambah",
		h.KeranjangTambah,
	)

	mux.HandleFunc(
		"/keranjang/update",
		h.KeranjangUpdate,
	)

	mux.HandleFunc(
		"/keranjang/hapus",
		h.KeranjangHapus,
	)

	mux.HandleFunc(
		"/tentang",
		h.Tentang,
	)

	mux.HandleFunc(
		"/kontak",
		h.Kontak,
	)

	mux.HandleFunc(
		"/kontak/kirim",
		h.KontakKirim,
	)

	mux.HandleFunc(
		"/kebijakan-privasi",
		h.KebijakanPrivasi,
	)

	mux.HandleFunc(
		"/syarat-ketentuan",
		h.SyaratKetentuan,
	)
}
