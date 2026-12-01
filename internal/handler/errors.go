package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/bilaaah/SeduhPoin/internal/model"
	"github.com/bilaaah/SeduhPoin/internal/repository"
)

func gagal(w http.ResponseWriter, err error) {
	if errors.Is(err, model.ErrNotFound) {
		http.Error(w, "Data tidak ditemukan", http.StatusNotFound)
		return
	}
	// Rincian penyebab disimpan di log server, bukan dikirim ke browser,
	// supaya detail internal (SQL, koneksi) tidak bocor ke pengguna.
	log.Printf("error: %v", err)
	http.Error(w, "Terjadi kesalahan pada server. Silakan coba lagi.", http.StatusInternalServerError)
}

// gagalValidasi menulis pesan validasi dari repository sebagai 400, error
// lain diperlakukan sebagai kegagalan server.
func gagalValidasi(w http.ResponseWriter, err error) {
	var validasi repository.ErrValidasi
	if errors.As(err, &validasi) {
		http.Error(w, validasi.Error(), http.StatusBadRequest)
		return
	}
	gagal(w, err)
}
