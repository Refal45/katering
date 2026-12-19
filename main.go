package main

import (
	"log"
	"net/http"
	"time"

	"katering-go/database"
	"katering-go/publik"
)

func main() {
	// 1. Koneksi database
	db := database.KoneksiDatabase()
	defer db.Close()

	// 2. Inisialisasi repository publik
	publicRepo := publik.NewRepository(db)

	// 3. Inisialisasi handler publik
	publikHandler, err := publik.NewHandler(publicRepo)
	if err != nil {
		log.Fatalf("Gagal memuat handler publik: %v", err)
	}

	// 4. Inisialisasi HTTP router
	mux := http.NewServeMux()

	// 5. Daftarkan route publik
	publikHandler.RegisterRoutes(mux)

	// 6. Sajikan file static (CSS, JavaScript, gambar)
	staticFS := http.FileServer(http.Dir("./static"))

	mux.Handle(
		"/static/",
		http.StripPrefix("/static/", staticFS),
	)

	// 7. Konfigurasi server
	server := &http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 8. Jalankan server
	log.Println("===================================")
	log.Println("       DapurDana - Server")
	log.Println("===================================")
	log.Println(" Status : Berjalan")
	log.Println(" URL    : http://localhost:8081")
	log.Println("===================================")

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatalf("Server gagal dijalankan: %v", err)
	}
}
