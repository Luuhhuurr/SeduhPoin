package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/bilaaah/SeduhPoin/internal/model"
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
