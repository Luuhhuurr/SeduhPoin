package repository

import (
	"context"
	"database/sql"
	"errors"
)

// BatalkanTransaksi membatalkan pesanan kasir secara atomik (Lingkup 4 - Hilal):
// 1. Validasi transaksi berstatus SELESAI
// 2. Mengembalikan stok produk berdasarkan transaksi_item (qty)
// 3. Membatalkan poin reward yang diperoleh transaksi ini (void)
// 4. Mengembalikan poin yang pernah ditukarkan ke saldo aktif member (masa berlaku 6 bulan)
// 5. Mengembalikan kuota voucher dan counter promo yang digunakan
// 6. Mengubah status transaksi menjadi DIBATALKAN
// 7. Menghitung ulang total belanja 3 bulan & tingkat member
func (r *AdminRepo) BatalkanTransaksi(ctx context.Context, transaksiID int) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Pastikan transaksi ada, kunci baris, dan cek status SELESAI
	var status string
	var memberID sql.NullInt64
	var voucherID sql.NullInt64
	var poinDigunakan int

	err = tx.QueryRowContext(ctx, `
		SELECT status, member_id, voucher_id, poin_digunakan
		FROM transaksi
		WHERE id = ?
		FOR UPDATE
	`, transaksiID).Scan(&status, &memberID, &voucherID, &poinDigunakan)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrValidasi{Pesan: "Transaksi tidak ditemukan"}
	}
	if err != nil {
		return err
	}
	if status != "SELESAI" {
		return ErrValidasi{Pesan: "Transaksi tidak dapat dibatalkan atau sudah berstatus batal"}
	}

	// 2. Kembalikan stok produk berdasarkan transaksi_item (ti.qty)
	_, err = tx.ExecContext(ctx, `
		UPDATE produk p
		JOIN transaksi_item ti ON ti.produk_id = p.id
		SET p.stok = p.stok + ti.qty
		WHERE ti.transaksi_id = ?
	`, transaksiID)
	if err != nil {
		return err
	}

	// 3. Batalkan poin reward yang diperoleh transaksi ini (void)
	_, err = tx.ExecContext(ctx, `
		UPDATE poin_member
		SET status = 'DIBATALKAN', sisa = 0
		WHERE transaksi_id = ? AND status = 'AKTIF'
	`, transaksiID)
	if err != nil {
		return err
	}

	// 4. Kembalikan poin yang pernah ditukar ke batch asalnya (FEFO)
	if memberID.Valid && memberID.Int64 > 0 && poinDigunakan > 0 {
		if err := pulihkanPoin(ctx, tx, transaksiID, memberID.Int64, poinDigunakan); err != nil {
			return err
		}
	}

	// 5. Kembalikan kuota voucher jika transaksi menggunakan voucher
	if voucherID.Valid && voucherID.Int64 > 0 {
		_, err = tx.ExecContext(ctx, `
			UPDATE voucher SET terpakai = GREATEST(terpakai - 1, 0) WHERE id = ?
		`, voucherID.Int64)
		if err != nil {
			return err
		}
	}

	// Kembalikan pemakaian promo dari ledger transaksi_promo (Lingkup 6 Luhur)
	_, err = tx.ExecContext(ctx, `
		UPDATE promo p
		JOIN transaksi_promo tp ON tp.promo_id = p.id
		SET p.terpakai = GREATEST(p.terpakai - 1, 0)
		WHERE tp.transaksi_id = ?
	`, transaksiID)
	if err != nil {
		return err
	}

	// 6. Ubah status transaksi menjadi DIBATALKAN
	_, err = tx.ExecContext(ctx, `
		UPDATE transaksi SET status = 'DIBATALKAN' WHERE id = ?
	`, transaksiID)
	if err != nil {
		return err
	}

	// 7. Hitung ulang akumulasi belanja 3 bulan & tingkat member jika transaksi punya member
	if memberID.Valid && memberID.Int64 > 0 {
		_, err = tx.ExecContext(ctx, sqlPerbaruiTierMember, memberID.Int64, memberID.Int64)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// pulihkanPoin mengembalikan poin yang ditukar sebuah transaksi ke batch poin
// asalnya sehingga masa berlaku dan struktur batch tetap konsisten. Alokasi
// batch dicatat di tabel transaksi_poin.
//
// Poin hanya dikembalikan ke batch yang masih bisa ditukar (status AKTIF dan
// belum kedaluwarsa). Bila batch asalnya sudah dibatalkan atau kedaluwarsa,
// poin diterbitkan sebagai batch baru dengan masa berlaku 6 bulan — kalau
// tidak, poin member hilang tanpa jejak saat transaksi dibatalkan.
func pulihkanPoin(ctx context.Context, tx *sql.Tx, transaksiID int, memberID int64, jumlah int) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT poin_id, jumlah FROM transaksi_poin WHERE transaksi_id = ? ORDER BY id ASC
	`, transaksiID)
	if err != nil {
		return err
	}
	type alokasi struct {
		poinID int64
		jumlah int
	}
	var daftar []alokasi
	for rows.Next() {
		var a alokasi
		if err := rows.Scan(&a.poinID, &a.jumlah); err != nil {
			rows.Close()
			return err
		}
		daftar = append(daftar, a)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	sisa := jumlah
	for _, a := range daftar {
		if sisa <= 0 {
			break
		}
		kembalikan := a.jumlah
		if kembalikan > sisa {
			kembalikan = sisa
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE poin_member
			SET sisa = LEAST(sisa + ?, jumlah)
			WHERE id = ? AND member_id = ?
			  AND status = 'AKTIF' AND kadaluarsa_at > NOW()
		`, kembalikan, a.poinID, memberID)
		if err != nil {
			return err
		}
		terpakai, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if terpakai > 0 {
			sisa -= kembalikan
		}
	}

	if sisa > 0 {
		// Batch asal tidak bisa dipakai lagi (sudah dibatalkan/kedaluwarsa)
		// atau transaksi lama belum punya catatan alokasi. Terbitkan batch
		// baru supaya poin member tetap utuh dan bisa ditukar.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO poin_member (member_id, transaksi_id, jumlah, sisa, diperoleh_at, kadaluarsa_at, status)
			VALUES (?, NULL, ?, ?, NOW(), NOW() + INTERVAL 6 MONTH, 'AKTIF')
		`, memberID, sisa, sisa); err != nil {
			return err
		}
	}

	return nil
}
