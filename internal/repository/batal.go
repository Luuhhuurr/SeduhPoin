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
		return errors.New("transaksi tidak ditemukan")
	}
	if err != nil {
		return err
	}
	if status != "SELESAI" {
		return errors.New("transaksi tidak dapat dibatalkan atau sudah berstatus batal")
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
		_, err = tx.ExecContext(ctx, `
			UPDATE member m
			LEFT JOIN (
				SELECT member_id, SUM(total_bayar) AS total
				FROM transaksi
				WHERE status = 'SELESAI' AND member_id = ?
				  AND created_at >= NOW() - INTERVAL 3 MONTH
				GROUP BY member_id
			) t ON t.member_id = m.id
			SET m.total_belanja_3_bulan = COALESCE(t.total, 0),
			    m.tingkat = IF(COALESCE(t.total, 0) >= 1500000, 'GOLD', 'SILVER')
			WHERE m.id = ?
		`, memberID.Int64, memberID.Int64)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// pulihkanPoin mengembalikan poin yang ditukar sebuah transaksi ke batch poin
// asalnya sehingga masa berlaku dan struktur batch tetap konsisten. Alokasi
// batch dicatat di tabel transaksi_poin; transaksi lama yang belum punya
// catatan memakai pendekatan batch terdekat yang masih berlaku.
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
		if _, err := tx.ExecContext(ctx, `
			UPDATE poin_member SET sisa = LEAST(sisa + ?, jumlah) WHERE id = ?
		`, kembalikan, a.poinID); err != nil {
			return err
		}
		sisa -= kembalikan
	}

	if sisa > 0 {
		// Transaksi lama tanpa catatan alokasi: kembalikan ke batch aktif
		// yang paling dekat kedaluwarsa dan masih punya ruang.
		batches, err := tx.QueryContext(ctx, `
			SELECT id, jumlah, sisa
			FROM poin_member
			WHERE member_id = ? AND status = 'AKTIF' AND kadaluarsa_at > NOW()
			ORDER BY kadaluarsa_at ASC, id ASC
			FOR UPDATE
		`, memberID)
		if err != nil {
			return err
		}
		defer batches.Close()
		for batches.Next() {
			var id, jumlahBatch, sisaBatch int64
			if err := batches.Scan(&id, &jumlahBatch, &sisaBatch); err != nil {
				return err
			}
			if sisa <= 0 {
				break
			}
			ruang := jumlahBatch - sisaBatch
			if ruang <= 0 {
				continue
			}
			kembalikan := ruang
			if int64(sisa) < kembalikan {
				kembalikan = int64(sisa)
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE poin_member SET sisa = LEAST(sisa + ?, jumlah) WHERE id = ?
			`, kembalikan, id); err != nil {
				return err
			}
			sisa -= int(kembalikan)
		}
		if err := batches.Err(); err != nil {
			return err
		}
	}

	return nil
}
