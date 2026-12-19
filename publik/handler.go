package publik

import (
	"html/template"
	"net/http"
	"path/filepath"
)

type Handler struct {
	templates map[string]*template.Template
}

type PageData struct {
	Title       string
	Description string
	ActivePage  string
}

func NewHandler(repo *Repository) (*Handler, error) {
	pages := map[string]string{
		"beranda":           "beranda.html",
		"tentang":           "tentang.html",
		"kontak":            "kontak.html",
		"syarat-ketentuan":  "syarat-ketentuan.html",
		"kebijakan-privasi": "kebijakan-privasi.html",
	}

	h := &Handler{
		templates: make(map[string]*template.Template),
	}

	for page, filename := range pages {
		path := filepath.Join("templates", "publik", filename)

		tmpl, err := template.ParseFiles(path)
		if err != nil {
			return nil, err
		}

		h.templates[page] = tmpl
	}

	return h, nil
}

// RegisterRoutes mendaftarkan seluruh halaman publik.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.Beranda)
	mux.HandleFunc("/tentang", h.Tentang)
	mux.HandleFunc("/kontak", h.Kontak)
	mux.HandleFunc("/syarat-ketentuan", h.SyaratKetentuan)
	mux.HandleFunc("/kebijakan-privasi", h.KebijakanPrivasi)
}

// render digunakan untuk menampilkan halaman HTML.
func (h *Handler) render(
	w http.ResponseWriter,
	page string,
	data PageData,
) {
	tmpl, exists := h.templates[page]
	if !exists {
		http.Error(w, "Halaman tidak ditemukan", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := tmpl.Execute(w, data)
	if err != nil {
		http.Error(
			w,
			"Gagal menampilkan halaman",
			http.StatusInternalServerError,
		)
		return
	}
}

// Beranda menampilkan halaman utama publik.
func (h *Handler) Beranda(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	h.render(w, "beranda", PageData{
		Title:       "DapurDana - Pembukuan Digital UMKM Katering",
		Description: "Kelola keuangan usaha katering secara digital dan transparan.",
		ActivePage:  "beranda",
	})
}

// Tentang menampilkan informasi platform.
func (h *Handler) Tentang(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	h.render(w, "tentang", PageData{
		Title:      "Tentang Kami - DapurDana",
		ActivePage: "tentang",
	})
}

// Kontak menampilkan halaman kontak.
func (h *Handler) Kontak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	h.render(w, "kontak", PageData{
		Title:      "Hubungi Kami - DapurDana",
		ActivePage: "kontak",
	})
}

// SyaratKetentuan menampilkan halaman syarat dan ketentuan.
func (h *Handler) SyaratKetentuan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	h.render(w, "syarat-ketentuan", PageData{
		Title:      "Syarat dan Ketentuan - DapurDana",
		ActivePage: "syarat-ketentuan",
	})
}

// KebijakanPrivasi menampilkan halaman kebijakan privasi.
func (h *Handler) KebijakanPrivasi(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	h.render(w, "kebijakan-privasi", PageData{
		Title:      "Kebijakan Privasi - DapurDana",
		ActivePage: "kebijakan-privasi",
	})
}
