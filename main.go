package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"kopi-go/auth"
	"kopi-go/database"
	"kopi-go/penjual"
	"kopi-go/publik"
)

// =============================================================================
// KONFIGURASI
// =============================================================================

const (
	userIDCookieName   = "user_id"
	userRoleCookieName = "user_role"

	maxBodySize    = 10 << 20 // 10 MB
	maxHeaderBytes = 1 << 20  // 1 MB
)

// =============================================================================
// TIPE MIDDLEWARE
// =============================================================================

type Middleware func(http.Handler) http.Handler

// =============================================================================
// CHAIN MIDDLEWARE
// =============================================================================

func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}

	return h
}

// =============================================================================
// CONTEXT KEY
// =============================================================================

type contextKey string

const requestIDKey contextKey = "requestID"

// =============================================================================
// 1. RECOVERY
// =============================================================================

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			if rec := recover(); rec != nil {

				id, _ := r.Context().Value(requestIDKey).(string)

				log.Printf(
					"[%s] PANIC: %v %s %s",
					id,
					rec,
					r.Method,
					r.URL.Path,
				)

				http.Error(
					w,
					"Internal Server Error",
					http.StatusInternalServerError,
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// =============================================================================
// 2. REQUEST ID
// =============================================================================

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		b := make([]byte, 16)

		if _, err := rand.Read(b); err != nil {
			b = []byte(
				strconv.FormatInt(
					time.Now().UnixNano(),
					10,
				),
			)
		}

		id := base64.RawURLEncoding.EncodeToString(b)

		w.Header().Set(
			"X-Request-Id",
			id,
		)

		ctx := context.WithValue(
			r.Context(),
			requestIDKey,
			id,
		)

		next.ServeHTTP(
			w,
			r.WithContext(ctx),
		)
	})
}

// =============================================================================
// 3. LOGGING
// =============================================================================

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (sw *statusWriter) WriteHeader(code int) {

	if !sw.wrote {
		sw.status = code
		sw.wrote = true

		sw.ResponseWriter.WriteHeader(code)
		return
	}

	// Jangan panggil WriteHeader dua kali.
}

func (sw *statusWriter) Write(b []byte) (int, error) {

	if !sw.wrote {
		sw.status = http.StatusOK
		sw.wrote = true
	}

	return sw.ResponseWriter.Write(b)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		sw := &statusWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(
			sw,
			r,
		)

		id, _ := r.Context().Value(requestIDKey).(string)

		log.Printf(
			"[%s] %s %s %s -> %d (%s)",
			id,
			clientIP(r),
			r.Method,
			r.URL.RequestURI(),
			sw.status,
			time.Since(start),
		)
	})
}

// =============================================================================
// 4. SECURITY HEADERS
// =============================================================================

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		h := w.Header()

		h.Set(
			"X-Content-Type-Options",
			"nosniff",
		)

		h.Set(
			"X-Frame-Options",
			"SAMEORIGIN",
		)

		h.Set(
			"X-XSS-Protection",
			"1; mode=block",
		)

		h.Set(
			"Referrer-Policy",
			"strict-origin-when-cross-origin",
		)

		h.Set(
			"Permissions-Policy",
			"geolocation=(), microphone=(), camera=(), payment=()",
		)

		h.Set(
			"Cross-Origin-Opener-Policy",
			"same-origin",
		)

		h.Set(
			"Cross-Origin-Resource-Policy",
			"same-origin",
		)

		h.Set(
			"Strict-Transport-Security",
			"max-age=31536000; includeSubDomains",
		)

		h.Set(
			"Content-Security-Policy",
			"default-src 'self'; "+
				"img-src 'self' data: https:; "+
				"style-src 'self' 'unsafe-inline' https://cdnjs.cloudflare.com https://fonts.googleapis.com; "+
				"script-src 'self' 'unsafe-inline'; "+
				"font-src 'self' data: https://cdnjs.cloudflare.com https://fonts.gstatic.com; "+
				"connect-src 'self' https://maps.googleapis.com https://maps.gstatic.com https://www.google.com; "+
				"frame-src 'self' https://www.google.com https://maps.google.com https://maps.gstatic.com; "+
				"child-src 'self' https://www.google.com https://maps.google.com https://maps.gstatic.com; "+
				"frame-ancestors 'self'; "+
				"base-uri 'self'; "+
				"form-action 'self'",
		)

		next.ServeHTTP(
			w,
			r,
		)
	})
}

// =============================================================================
// 5. MAX BODY SIZE
// =============================================================================

func MaxBodySize(limit int64) Middleware {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.Body != nil {
				r.Body = http.MaxBytesReader(
					w,
					r.Body,
					limit,
				)
			}

			next.ServeHTTP(
				w,
				r,
			)
		})
	}
}

// =============================================================================
// 6. CSRF PROTECTION
// =============================================================================

func CSRFProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {

		case http.MethodGet,
			http.MethodHead,
			http.MethodOptions:

			next.ServeHTTP(w, r)
			return
		}

		origin := strings.TrimSpace(
			r.Header.Get("Origin"),
		)

		// Jika Origin kosong, coba gunakan Referer.
		if origin == "" {

			ref := strings.TrimSpace(
				r.Header.Get("Referer"),
			)

			if ref != "" {

				if u, err := url.Parse(ref); err == nil {
					origin = u.Scheme + "://" + u.Host
				}
			}
		}

		if origin == "" {
			http.Error(
				w,
				"Forbidden: missing origin",
				http.StatusForbidden,
			)
			return
		}

		u, err := url.Parse(origin)

		if err != nil {
			http.Error(
				w,
				"Forbidden: invalid origin",
				http.StatusForbidden,
			)
			return
		}

		if !strings.EqualFold(
			u.Host,
			r.Host,
		) {
			http.Error(
				w,
				"Forbidden: cross-site request",
				http.StatusForbidden,
			)
			return
		}

		next.ServeHTTP(
			w,
			r,
		)
	})
}

// =============================================================================
// 7. RATE LIMITER
// =============================================================================

type visitor struct {
	count     int
	lastReset time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    int
	window   time.Duration
}

func NewRateLimiter(
	limit int,
	window time.Duration,
) *RateLimiter {

	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		limit:    limit,
		window:   window,
	}

	go rl.cleanup()

	return rl
}

func (rl *RateLimiter) cleanup() {

	ticker := time.NewTicker(
		rl.window,
	)

	defer ticker.Stop()

	for range ticker.C {

		rl.mu.Lock()

		now := time.Now()

		for ip, v := range rl.visitors {

			if now.Sub(v.lastReset) > rl.window {
				delete(
					rl.visitors,
					ip,
				)
			}
		}

		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Middleware(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ip := clientIP(r)

		rl.mu.Lock()

		v, ok := rl.visitors[ip]

		now := time.Now()

		if !ok ||
			now.Sub(v.lastReset) > rl.window {

			rl.visitors[ip] = &visitor{
				count:     1,
				lastReset: now,
			}

			rl.mu.Unlock()

			next.ServeHTTP(
				w,
				r,
			)

			return
		}

		if v.count >= rl.limit {

			rl.mu.Unlock()

			w.Header().Set(
				"Retry-After",
				strconv.Itoa(
					int(rl.window.Seconds()),
				),
			)

			http.Error(
				w,
				"Too Many Requests",
				http.StatusTooManyRequests,
			)

			return
		}

		v.count++

		rl.mu.Unlock()

		next.ServeHTTP(
			w,
			r,
		)
	})
}

// =============================================================================
// 8. AUTH GUARD UNTUK PENJUAL
// =============================================================================

func RequireAuth(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// ---------------------------------------------------------------------
		// CEK USER ID
		// ---------------------------------------------------------------------

		userIDCookie, err := r.Cookie(
			userIDCookieName,
		)

		if err != nil ||
			strings.TrimSpace(userIDCookie.Value) == "" {

			if wantsJSON(r) {
				http.Error(
					w,
					"Unauthorized",
					http.StatusUnauthorized,
				)
				return
			}

			http.Redirect(
				w,
				r,
				"/login",
				http.StatusSeeOther,
			)

			return
		}

		// ---------------------------------------------------------------------
		// CEK ROLE
		// ---------------------------------------------------------------------

		roleCookie, err := r.Cookie(
			userRoleCookieName,
		)

		if err != nil {
			clearAuthCookies(w)

			if wantsJSON(r) {
				http.Error(
					w,
					"Forbidden",
					http.StatusForbidden,
				)
				return
			}

			http.Redirect(
				w,
				r,
				"/login",
				http.StatusSeeOther,
			)

			return
		}

		role := strings.ToLower(
			strings.TrimSpace(
				roleCookie.Value,
			),
		)

		// ---------------------------------------------------------------------
		// HANYA ROLE PENJUAL YANG BOLEH MASUK
		// ---------------------------------------------------------------------

		if role != "penjual" {

			clearAuthCookies(w)

			if wantsJSON(r) {
				http.Error(
					w,
					"Forbidden",
					http.StatusForbidden,
				)
				return
			}

			http.Redirect(
				w,
				r,
				"/login",
				http.StatusSeeOther,
			)

			return
		}

		// ---------------------------------------------------------------------
		// AUTH BERHASIL
		// ---------------------------------------------------------------------

		next.ServeHTTP(
			w,
			r,
		)
	})
}

// =============================================================================
// HELPER — CEK REQUEST JSON
// =============================================================================

func wantsJSON(r *http.Request) bool {

	return strings.Contains(
		r.Header.Get("Accept"),
		"application/json",
	) ||
		r.Header.Get("X-Requested-With") ==
			"XMLHttpRequest"
}

// =============================================================================
// HELPER — HAPUS COOKIE AUTH
// =============================================================================

func clearAuthCookies(w http.ResponseWriter) {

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
// HELPER — AMBIL IP CLIENT
// =============================================================================

func clientIP(r *http.Request) string {

	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {

		if ip := strings.TrimSpace(
			strings.Split(xff, ",")[0],
		); ip != "" {
			return ip
		}
	}

	if xr := strings.TrimSpace(
		r.Header.Get("X-Real-IP"),
	); xr != "" {
		return xr
	}

	host, _, err := net.SplitHostPort(
		r.RemoteAddr,
	)

	if err != nil {
		return r.RemoteAddr
	}

	return host
}

// =============================================================================
// MAIN
// =============================================================================

func main() {

	// =========================================================================
	// 1. DATABASE
	// =========================================================================

	db := database.KoneksiDatabase()

	if db == nil {
		log.Fatal("Koneksi database gagal.")
	}

	defer db.Close()

	// =========================================================================
	// 2. TEMPLATE FUNCTION
	// =========================================================================

	tplFuncMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}

	// =========================================================================
	// 3. TEMPLATE AUTH
	// =========================================================================

	authTemplates, err := template.
		New("auth").
		Funcs(tplFuncMap).
		ParseGlob("templates/auth/*.html")

	if err != nil {
		log.Fatal(
			"Gagal membaca template auth: ",
			err,
		)
	}

	// =========================================================================
	// 4. TEMPLATE PUBLIK
	// =========================================================================

	publikTemplates, err := template.
		New("publik").
		Funcs(tplFuncMap).
		ParseGlob("templates/publik/*.html")

	if err != nil {
		log.Fatal(
			"Gagal membaca template publik: ",
			err,
		)
	}

	// =========================================================================
	// 5. TEMPLATE PENJUAL
	// =========================================================================
	// Termasuk templates/penjual/logout.html — otomatis ter-parse di sini
	// karena menggunakan pattern *.html.
	// =========================================================================

	penjualTemplates, err := template.
		New("penjual").
		Funcs(tplFuncMap).
		ParseGlob("templates/penjual/*.html")

	if err != nil {
		log.Fatal(
			"Gagal membaca template penjual: ",
			err,
		)
	}

	// =========================================================================
	// 6. REPOSITORY
	// =========================================================================

	publikRepository := &publik.Repository{
		DB: db,
	}

	authRepository := &auth.Repository{
		DB: db,
	}

	penjualRepository := &penjual.Repository{
		DB: db,
	}

	// =========================================================================
	// 7. HANDLER
	// =========================================================================

	publikHandler := &publik.Handler{
		Repository: publikRepository,
		Templates:  publikTemplates,
	}

	authHandler := &auth.Handler{
		Repository: authRepository,
		Templates:  authTemplates,
	}

	penjualHandler := &penjual.Handler{
		Repository: penjualRepository,
		Templates:  penjualTemplates,
	}

	// =========================================================================
	// 8. ROUTER UTAMA
	// =========================================================================

	mux := http.NewServeMux()

	// -------------------------------------------------------------------------
	// PUBLIC
	// -------------------------------------------------------------------------

	publikHandler.Routes(mux)

	// -------------------------------------------------------------------------
	// AUTH
	// -------------------------------------------------------------------------

	authHandler.Routes(mux)

	// =========================================================================
	// 9. ROUTER PENJUAL
	// =========================================================================

	penjualMux := http.NewServeMux()

	// -------------------------------------------------------------------------
	// DASHBOARD PENJUAL
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual",
		penjualHandler.Beranda,
	)

	penjualMux.HandleFunc(
		"/penjual/",
		penjualHandler.Beranda,
	)

	// -------------------------------------------------------------------------
	// PRODUK
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual/produk",
		penjualHandler.Produk,
	)

	penjualMux.HandleFunc(
		"/penjual/produk/tambah",
		penjualHandler.TambahProduk,
	)

	penjualMux.HandleFunc(
		"/penjual/produk/hapus",
		penjualHandler.HapusProduk,
	)

	penjualMux.HandleFunc(
		"/penjual/produk/toggle",
		penjualHandler.ToggleProduk,
	)

	// -------------------------------------------------------------------------
	// KATEGORI
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual/kategori",
		penjualHandler.Kategori,
	)

	// -------------------------------------------------------------------------
	// PESANAN
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual/pesanan",
		penjualHandler.Pesanan,
	)

	penjualMux.HandleFunc(
		"/penjual/pesanan/detail",
		penjualHandler.DetailPesanan,
	)

	penjualMux.HandleFunc(
		"/penjual/pesanan/status",
		penjualHandler.UpdateStatusPesanan,
	)

	// -------------------------------------------------------------------------
	// PENJUALAN
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual/penjualan",
		penjualHandler.Penjualan,
	)

	// -------------------------------------------------------------------------
	// PROFIL
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual/profil",
		penjualHandler.Profil,
	)

	penjualMux.HandleFunc(
		"/penjual/profil/update",
		penjualHandler.UpdateProfil,
	)

	penjualMux.HandleFunc(
		"/penjual/profil/password",
		penjualHandler.UpdatePassword,
	)

	// -------------------------------------------------------------------------
	// LOGOUT PENJUAL
	// -------------------------------------------------------------------------
	// Handler Logout menangani 2 mode:
	//
	//   GET  /penjual/logout              → render templates/penjual/logout.html
	//   GET  /penjual/logout?confirm=1    → hapus cookie + JSON {"status":"success"}
	//   POST /penjual/logout?confirm=1    → hapus cookie + JSON {"status":"success"}
	//
	// Route ini tetap di dalam penjualMux sehingga RequireAuth akan
	// memastikan hanya user penjual yang login yang bisa akses.
	// -------------------------------------------------------------------------

	penjualMux.HandleFunc(
		"/penjual/logout",
		penjualHandler.Logout,
	)

	// =========================================================================
	// 10. PROTECT SELURUH ROUTE PENJUAL
	// =========================================================================

	protectedPenjual := RequireAuth(
		penjualMux,
	)

	mux.Handle(
		"/penjual",
		protectedPenjual,
	)

	mux.Handle(
		"/penjual/",
		protectedPenjual,
	)

	// =========================================================================
	// 11. STATIC
	// =========================================================================

	staticServer := http.FileServer(
		http.Dir("static"),
	)

	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			staticServer,
		),
	)

	// =========================================================================
	// 12. UPLOADS
	// =========================================================================

	uploadServer := http.FileServer(
		http.Dir("uploads"),
	)

	mux.Handle(
		"/uploads/",
		http.StripPrefix(
			"/uploads/",
			uploadServer,
		),
	)

	// =========================================================================
	// 13. RATE LIMITER
	// =========================================================================

	rl := NewRateLimiter(
		200,
		time.Minute,
	)

	// =========================================================================
	// 14. GLOBAL MIDDLEWARE
	// =========================================================================

	handler := Chain(
		mux,

		Recovery,
		RequestID,
		Logging,
		SecurityHeaders,
		MaxBodySize(maxBodySize),
		CSRFProtection,
		rl.Middleware,
	)

	// =========================================================================
	// 15. HTTP SERVER
	// =========================================================================

	server := &http.Server{
		Addr: ":8080",

		Handler: handler,

		ReadTimeout: 15 * time.Second,

		ReadHeaderTimeout: 5 * time.Second,

		WriteTimeout: 30 * time.Second,

		IdleTimeout: 60 * time.Second,

		MaxHeaderBytes: maxHeaderBytes,
	}

	// =========================================================================
	// 16. INFORMASI SERVER
	// =========================================================================

	log.Println("==============================================")
	log.Println("                 KOPI KITA")
	log.Println("==============================================")
	log.Println("Server  : http://localhost:8080")
	log.Println("Public  : http://localhost:8080/")
	log.Println("Login   : http://localhost:8080/login")
	log.Println("Register: http://localhost:8080/register")
	log.Println("Penjual : http://localhost:8080/penjual")
	log.Println("Logout  : http://localhost:8080/penjual/logout")
	log.Println("==============================================")

	// =========================================================================
	// 17. START SERVER
	// =========================================================================

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {

		log.Fatal(
			"Server gagal dijalankan: ",
			err,
		)
	}
}
