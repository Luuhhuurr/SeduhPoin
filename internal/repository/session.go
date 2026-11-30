package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/bilaaah/SeduhPoin/internal/model"
)

// maksSesiPerUser adalah jumlah sesi aktif yang dipertahankan per pengguna.
// Sesi yang lebih lama dicabut supaya token lama tidak tetap berlaku.
const maksSesiPerUser = 3

type SessionRepo struct {
	DB *sql.DB
}

// hashToken mengubah token mentah menjadi sidik jari SHA-256. Yang disimpan di
// database adalah hash-nya, bukan tokennya, sehingga bocornya dump database
// tidak langsung memberi akses login.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Buat membuat token session baru untuk pengguna dan menyimpannya sebagai hash.
func (r *SessionRepo) Buat(ctx context.Context, userID int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)

	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO sessions (token, user_id, expires_at)
		VALUES (?, ?, NOW() + INTERVAL 7 DAY)`, hashToken(token), userID)

	return token, err
}

// UserDariToken mengembalikan user pemilik token yang masih berlaku.
func (r *SessionRepo) UserDariToken(ctx context.Context, token string) (model.User, error) {
	var u model.User

	err := r.DB.QueryRowContext(ctx, `
		SELECT u.id, u.nama, u.email, u.role, COALESCE(u.cabang_id, 0)
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > NOW()`, hashToken(token),
	).Scan(&u.ID, &u.Nama, &u.Email, &u.Role, &u.CabangID)

	if errors.Is(err, sql.ErrNoRows) {
		return u, model.ErrNotFound
	}

	return u, err
}

// Hapus mencabut satu sesi.
func (r *SessionRepo) Hapus(ctx context.Context, token string) error {
	_, err := r.DB.ExecContext(ctx,
		"DELETE FROM sessions WHERE token = ?", hashToken(token))

	return err
}

// BersihkanMilikUser mencabut sesi lama milik pengguna dan menghapus sesi yang
// sudah kedaluwarsa. Sesi terbaru (maksSesiPerUser) tetap dipertahankan agar
// pengguna tidak kehilangan login di perangkat lain.
func (r *SessionRepo) BersihkanMilikUser(ctx context.Context, userID int64) error {
	_, err := r.DB.ExecContext(ctx, `
		DELETE FROM sessions
		WHERE user_id = ?
		  AND token NOT IN (
		      SELECT token FROM (
		          SELECT token FROM sessions
		          WHERE user_id = ?
		          ORDER BY expires_at DESC, token DESC
		          LIMIT ?
		      ) x
		  )
	`, userID, userID, maksSesiPerUser)

	if err != nil {
		return err
	}

	_, err = r.DB.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= NOW()")
	return err
}
