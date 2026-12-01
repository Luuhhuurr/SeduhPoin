package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/bilaaah/SeduhPoin/internal/kalkulasi"
	"github.com/bilaaah/SeduhPoin/internal/model"
)

// ErrValidasi menandai kesalahan input pengguna agar handler membalas 400,
// bukan 500.
type ErrValidasi struct{ Pesan string }

func (e ErrValidasi) Error() string { return e.Pesan }

// TambahTransaksiKasir menyimpan transaksi penjualan POS sekaligus mencatat
// item produk, pengurangan stok, promo kombinasi, penukaran poin FEFO,
// perolehan poin baru (6 bulan), serta ledger transaksi_promo.
//
// Subtotal, diskon, dan perolehan poin SELALU dihitung server dari data
// produk, promo, dan saldo poin member. Nilai yang dikirim kasir tidak pernah
// dipakai, sehingga kasir tidak dapat memanipulasi nominal transaksi.
func (r *AdminRepo) TambahTransaksiKasir(ctx context.Context, in model.TransaksiInput) error {
	if in.CabangID <= 0 {
		return ErrValidasi{Pesan: "Cabang transaksi belum dipilih"}
	}
	return r.prosesTransaksiPOS(ctx, in)
}

// prosesTransaksiPOS menjalankan seluruh logika Lingkup 3 secara atomik:
// validasi stok produk, kalkulasi diskon promo kombinasi & aturan bentrok voucher,
// penukaran poin FEFO (maks 50%), pengurangan stok, penyimpanan transaksi_item,
// pencatatan ledger transaksi_promo, dan penerbitan poin baru (Gold 1.5x, 6 bulan).
func (r *AdminRepo) prosesTransaksiPOS(ctx context.Context, in model.TransaksiInput) error {
	// Gabungkan item dengan produk_id yang sama.
	// Urutan produk diurutkan menaik supaya semua transaksi mengunci baris
	// produk dalam urutan yang sama. Kalau urutannya mengikuti form kasir,
	// dua kasir yang menjual produk sama dengan urutan berbeda bisa deadlock.
	urutID := []int{}
	qtyPerProduk := make(map[int]int)
	for _, it := range in.Items {
		if it.ProdukID <= 0 || it.Qty <= 0 {
			continue
		}
		if _, ok := qtyPerProduk[it.ProdukID]; !ok {
			urutID = append(urutID, it.ProdukID)
		}
		qtyPerProduk[it.ProdukID] += it.Qty
	}
	if len(urutID) == 0 {
		return ErrValidasi{Pesan: "Pilih minimal 1 produk dengan jumlah lebih dari 0"}
	}
	sort.Ints(urutID)

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Kunci baris produk & validasi stok tersedia
	var items []kalkulasi.Item
	subtotal := 0
	for _, pid := range urutID {
		qty := qtyPerProduk[pid]
		var it kalkulasi.Item
		var stok int
		var aktif bool
		err := tx.QueryRowContext(ctx, `
			SELECT id, COALESCE(kategori_id, 0), nama, harga, stok, aktif
			FROM produk
			WHERE id = ? AND deleted_at IS NULL
			FOR UPDATE
		`, pid).Scan(&it.ProdukID, &it.KategoriID, &it.Nama, &it.Harga, &stok, &aktif)
		if errors.Is(err, sql.ErrNoRows) || !aktif {
			return ErrValidasi{Pesan: fmt.Sprintf("Produk #%d tidak ditemukan atau sedang nonaktif", pid)}
		}
		if err != nil {
			return err
		}
		if stok < qty {
			return ErrValidasi{Pesan: fmt.Sprintf("Stok %s tidak mencukupi (tersisa %d, diminta %d)", it.Nama, stok, qty)}
		}
		it.Qty = qty
		subtotal += it.Harga * it.Qty
		items = append(items, it)
	}

	// 2. Ambil semua promo non-voucher yang aktif saat ini di cabang terpilih
	promos, err := ambilPromoAktifCabang(ctx, tx, in.CabangID)
	if err != nil {
		return err
	}

	// 3. Validasi kode voucher (jika diisi)
	var voucherPromo *kalkulasi.Promo
	var voucherID int
	kodeVoucher := strings.TrimSpace(in.VoucherKode)
	if kodeVoucher != "" {
		vp, vid, err := validasiVoucherPOS(ctx, tx, kodeVoucher, in.CabangID, subtotal)
		if err != nil {
			return err
		}
		voucherPromo = vp
		voucherID = vid
	}

	// 4. Ambil tingkat member & kunci batch poin aktif (FEFO) member terpilih
	tingkat := "SILVER"
	saldoPoin := 0
	var batches []batchPoin
	if in.MemberID > 0 {
		var aktif bool
		err := tx.QueryRowContext(ctx, `
			SELECT tingkat, aktif FROM member WHERE id = ?
		`, in.MemberID).Scan(&tingkat, &aktif)
		if errors.Is(err, sql.ErrNoRows) || !aktif {
			return ErrValidasi{Pesan: "Data member tidak ditemukan atau sedang nonaktif"}
		}
		if err != nil {
			return err
		}
		batches, err = kunciBatchPoin(ctx, tx, in.MemberID)
		if err != nil {
			return err
		}
		for _, b := range batches {
			saldoPoin += b.Sisa
		}
		if in.PoinDigunakan > saldoPoin {
			return ErrValidasi{Pesan: fmt.Sprintf("Poin yang ditukar (%d) melebihi saldo poin aktif member (%d poin)", in.PoinDigunakan, saldoPoin)}
		}
	} else {
		in.PoinDigunakan = 0
	}

	// 5. Jalankan kalkulasi promo kombinasi, aturan bentrok voucher, poin maks 50%, & reward poin baru
	hasil := kalkulasi.Hitung(items, promos, voucherPromo, saldoPoin, in.PoinDigunakan, tingkat)

	// Validasi jika kasir meminta tukar poin melebihi batas 50% total setelah promo
	maksPoin50 := (hasil.TotalSetelahPromo / 2) / kalkulasi.NilaiPoin
	if in.PoinDigunakan > maksPoin50 {
		return ErrValidasi{Pesan: fmt.Sprintf("Penukaran poin maksimal 50%% dari tagihan setelah promo (%d poin)", maksPoin50)}
	}

	// 6. Potong poin member dengan urutan FEFO dari batch yang sudah terkunci
	poinTukar, alokasi, err := tukarPoin(ctx, tx, batches, hasil.PoinDipakai)
	if err != nil {
		return err
	}

	var mID, vID any
	if in.MemberID > 0 {
		mID = in.MemberID
	}
	if voucherID > 0 && hasil.DiskonTransaksi > 0 {
		vID = voucherID
	}

	// 7. Simpan header transaksi
	res, err := tx.ExecContext(ctx, `
		INSERT INTO transaksi (cabang_id, member_id, voucher_id, poin_digunakan, subtotal, total_diskon, total_bayar, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'SELESAI')
	`, in.CabangID, mID, vID, poinTukar, hasil.Subtotal, hasil.TotalDiskon, hasil.TotalBayar)
	if err != nil {
		return err
	}
	transaksiID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	// 8. Simpan detail transaksi_item & kurangi stok produk
	for _, it := range hasil.Items {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO transaksi_item (transaksi_id, produk_id, qty, harga_satuan, diskon_satuan, subtotal_item)
			VALUES (?, ?, ?, ?, ?, ?)
		`, transaksiID, it.ProdukID, it.Qty, it.Harga, it.DiskonSatuan, it.SubtotalItem); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE produk SET stok = stok - ? WHERE id = ?
		`, it.Qty, it.ProdukID); err != nil {
			return err
		}
	}

	// 9. Catat ledger transaksi_promo & naikkan counter promo.terpakai / voucher.terpakai
	for _, p := range hasil.Promo {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO transaksi_promo (transaksi_id, promo_id, jenis, diskon)
			VALUES (?, ?, ?, ?)
		`, transaksiID, p.PromoID, p.Jenis, p.Diskon); err != nil {
			return err
		}
		// Increment bersifat kondisional: kalau kuota promo sudah habis
		// (mis. dipakai kasir lain di detik yang sama), transaksi ini
		// dibatalkan supaya kuota tidak pernah terlampaui.
		res, err := tx.ExecContext(ctx, `
			UPDATE promo SET terpakai = terpakai + 1
			WHERE id = ? AND (COALESCE(maksimal_pemakaian, 0) = 0 OR terpakai < maksimal_pemakaian)
		`, p.PromoID)
		if err != nil {
			return err
		}
		terpakai, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if terpakai == 0 {
			return ErrValidasi{Pesan: fmt.Sprintf("Kuota promo #%d sudah habis", p.PromoID)}
		}
	}
	if voucherID > 0 && hasil.DiskonTransaksi > 0 {
		res, err := tx.ExecContext(ctx, `
			UPDATE voucher SET terpakai = terpakai + 1 WHERE id = ? AND terpakai < kuota
		`, voucherID)
		if err != nil {
			return err
		}
		terpakai, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if terpakai == 0 {
			return ErrValidasi{Pesan: "Kuota pemakaian voucher sudah habis"}
		}
	}

	// 10. Terbitkan poin baru dengan masa berlaku 6 bulan
	if in.MemberID > 0 && hasil.PoinDidapat > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO poin_member (member_id, transaksi_id, jumlah, sisa, diperoleh_at, kadaluarsa_at, status)
			VALUES (?, ?, ?, ?, NOW(), NOW() + INTERVAL 6 MONTH, 'AKTIF')
		`, in.MemberID, transaksiID, hasil.PoinDidapat, hasil.PoinDidapat); err != nil {
			return err
		}
	}

	// 11. Catat batch poin yang terpakai supaya pembatalan dapat memulihkannya
	for _, a := range alokasi {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO transaksi_poin (transaksi_id, poin_id, jumlah) VALUES (?, ?, ?)
		`, transaksiID, a.PoinID, a.Jumlah); err != nil {
			return err
		}
	}

	// 12. Perbarui akumulasi belanja 3 bulan & tingkat member, supaya tier
	//     selalu mencerminkan transaksi terbaru (bukan hanya hasil evaluasi manual).
	//     Naik ke GOLD otomatis saat akumulasi mencapai batas, tapi member GOLD
	//     tidak otomatis turun ke SILVER: penurunan tier dilakukan lewat fitur
	//     evaluasi (/member/tier), sesuai pembagian tanggung jawab Lingkup 5.
	if in.MemberID > 0 {
		if _, err := tx.ExecContext(ctx, sqlPerbaruiTierMember, in.MemberID, in.MemberID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func ambilPromoAktifCabang(ctx context.Context, tx *sql.Tx, cabangID int) ([]kalkulasi.Promo, error) {
	// Baris promo dikunci (FOR UPDATE) supaya dua kasir yang menyimpan
	// transaksi bersamaan tidak bisa membaca kuota terpakai yang sama lalu
	// sama-sama memakai promo yang kuotanya tinggal satu.
	rows, err := tx.QueryContext(ctx, `
		SELECT p.id, p.kode, p.jenis, p.nilai, p.minimal_belanja
		FROM promo p
		WHERE p.aktif = 1
		  AND p.jenis <> 'VOUCHER'
		  AND NOW() BETWEEN p.mulai AND p.berakhir
		  AND (p.mulai_jam IS NULL OR p.berakhir_jam IS NULL OR CURTIME() BETWEEN p.mulai_jam AND p.berakhir_jam)
		  AND (COALESCE(p.maksimal_pemakaian, 0) = 0 OR p.terpakai < p.maksimal_pemakaian)
		  AND (
		      NOT EXISTS (SELECT 1 FROM promo_cabang pc WHERE pc.promo_id = p.id)
		      OR EXISTS (SELECT 1 FROM promo_cabang pc WHERE pc.promo_id = p.id AND pc.cabang_id = ?)
		  )
		ORDER BY p.id
		FOR UPDATE
	`, cabangID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []kalkulasi.Promo
	idx := make(map[int]int)
	for rows.Next() {
		var p kalkulasi.Promo
		if err := rows.Scan(&p.ID, &p.Kode, &p.Jenis, &p.Nilai, &p.MinimalBelanja); err != nil {
			return nil, err
		}
		p.ProdukIDs = make(map[int]bool)
		p.KategoriIDs = make(map[int]bool)
		idx[p.ID] = len(list)
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	if len(list) == 0 {
		return list, nil
	}

	rProd, err := tx.QueryContext(ctx, "SELECT promo_id, produk_id FROM promo_produk")
	if err != nil {
		return nil, err
	}
	for rProd.Next() {
		var pid, prid int
		if err := rProd.Scan(&pid, &prid); err != nil {
			rProd.Close()
			return nil, err
		}
		if i, ok := idx[pid]; ok {
			list[i].ProdukIDs[prid] = true
		}
	}
	if err := rProd.Err(); err != nil {
		rProd.Close()
		return nil, err
	}
	rProd.Close()

	rKat, err := tx.QueryContext(ctx, "SELECT promo_id, kategori_id FROM promo_kategori")
	if err != nil {
		return nil, err
	}
	for rKat.Next() {
		var pid, kid int
		if err := rKat.Scan(&pid, &kid); err != nil {
			rKat.Close()
			return nil, err
		}
		if i, ok := idx[pid]; ok {
			list[i].KategoriIDs[kid] = true
		}
	}
	if err := rKat.Err(); err != nil {
		rKat.Close()
		return nil, err
	}
	rKat.Close()

	return list, nil
}

func validasiVoucherPOS(ctx context.Context, tx *sql.Tx, kode string, cabangID, subtotal int) (*kalkulasi.Promo, int, error) {
	var vID, kuota, vTerpakai int
	var p kalkulasi.Promo
	var aktif, periodeOK, jamOK, kuotaPromoOK, cabangOK bool

	err := tx.QueryRowContext(ctx, `
		SELECT v.id, v.kuota, v.terpakai,
		       p.id, p.kode, p.jenis, p.nilai, p.minimal_belanja, p.aktif,
		       (NOW() BETWEEN p.mulai AND p.berakhir) AS periode_ok,
		       (p.mulai_jam IS NULL OR p.berakhir_jam IS NULL OR CURTIME() BETWEEN p.mulai_jam AND p.berakhir_jam) AS jam_ok,
		       (COALESCE(p.maksimal_pemakaian, 0) = 0 OR p.terpakai < p.maksimal_pemakaian) AS kuota_promo_ok,
		       (NOT EXISTS (SELECT 1 FROM promo_cabang pc WHERE pc.promo_id = p.id)
		        OR EXISTS (SELECT 1 FROM promo_cabang pc WHERE pc.promo_id = p.id AND pc.cabang_id = ?)) AS cabang_ok
		FROM voucher v
		JOIN promo p ON p.id = v.promo_id
		WHERE v.kode = ?
		FOR UPDATE
	`, cabangID, kode).Scan(
		&vID, &kuota, &vTerpakai,
		&p.ID, &p.Kode, &p.Jenis, &p.Nilai, &p.MinimalBelanja, &aktif,
		&periodeOK, &jamOK, &kuotaPromoOK, &cabangOK,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Kode voucher %q tidak ditemukan", kode)}
	}
	if err != nil {
		return nil, 0, err
	}
	if !aktif || !periodeOK {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Voucher %q sedang tidak aktif atau di luar periode berlaku", kode)}
	}
	if !jamOK {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Voucher %q hanya berlaku pada jam operasional promo", kode)}
	}
	if !cabangOK {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Voucher %q tidak berlaku di cabang ini", kode)}
	}
	if vTerpakai >= kuota || !kuotaPromoOK {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Kuota pemakaian voucher %q sudah habis", kode)}
	}
	if p.MinimalBelanja > 0 && subtotal < p.MinimalBelanja {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Voucher %q membutuhkan minimal belanja Rp%d", kode, p.MinimalBelanja)}
	}
	// Voucher harus menunjuk promo bertipe VOUCHER. Kalau tidak, satu promo
	// bisa mendapat diskon ganda (diskon produk + diskon voucher) dan
	// ledger hanya mencatat satu baris.
	if p.Jenis != "VOUCHER" {
		return nil, 0, ErrValidasi{Pesan: fmt.Sprintf("Kode voucher %q tidak valid untuk promo bertipe %s", kode, p.Jenis)}
	}
	return &p, vID, nil
}

// batchPoin adalah satu batch poin milik member beserta sisa saldonya.
type batchPoin struct {
	ID   int
	Sisa int
}

// kunciBatchPoin mengambil batch poin aktif milik member dengan urutan FEFO
// (yang paling dekat kedaluwarsa lebih dulu) dan mengunci barisnya supaya
// dua transaksi bersamaan tidak memakai poin yang sama.
func kunciBatchPoin(ctx context.Context, tx *sql.Tx, memberID int) ([]batchPoin, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, sisa
		FROM poin_member
		WHERE member_id = ? AND status = 'AKTIF' AND sisa > 0 AND kadaluarsa_at > NOW()
		ORDER BY kadaluarsa_at ASC, id ASC
		FOR UPDATE
	`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []batchPoin
	for rows.Next() {
		var b batchPoin
		if err := rows.Scan(&b.ID, &b.Sisa); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// tukarPoin mengonsumsi saldo poin dari batch yang sudah terkunci memakai FEFO.
// Mengembalikan jumlah poin yang terpakai beserta alokasi per batch supaya
// pembatalan transaksi dapat memulihkan saldo pada batch asalnya.
func tukarPoin(ctx context.Context, tx *sql.Tx, batches []batchPoin, jumlah int) (int, []model.AlokasiPoin, error) {
	if jumlah <= 0 {
		return 0, nil, nil
	}

	sisaTukar := jumlah
	var alokasi []model.AlokasiPoin
	for _, b := range batches {
		if sisaTukar <= 0 {
			break
		}
		potong := b.Sisa
		if potong > sisaTukar {
			potong = sisaTukar
		}
		if potong <= 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE poin_member SET sisa = sisa - ? WHERE id = ?", potong, b.ID); err != nil {
			return 0, nil, err
		}
		alokasi = append(alokasi, model.AlokasiPoin{PoinID: b.ID, Jumlah: potong})
		sisaTukar -= potong
	}
	return jumlah - sisaTukar, alokasi, nil
}
