package kalkulasi

import "sort"

const (
	NilaiPoin     = 1000  // 1 poin = Rp1.000
	KelipatanPoin = 10000 // 1 poin per kelipatan Rp10.000
)

type Item struct {
	ProdukID   int
	KategoriID int
	Nama       string
	Harga      int
	Qty        int
}

type Promo struct {
	ID             int
	Kode           string
	Jenis          string // PERSENTASE_PRODUK, POTONGAN_MIN_BELANJA, BUY2_GET1, VOUCHER
	Nilai          int
	MinimalBelanja int
	ProdukIDs      map[int]bool
	KategoriIDs    map[int]bool
}

type HasilItem struct {
	Item
	DiskonTotal  int
	DiskonSatuan int
	SubtotalItem int
}

type PemakaianPromo struct {
	PromoID int
	Jenis   string
	Diskon  int
}

type Hasil struct {
	Items             []HasilItem
	Subtotal          int
	DiskonProduk      int
	DiskonTransaksi   int
	TotalDiskon       int
	TotalSetelahPromo int
	PoinDipakai       int
	PotonganPoin      int
	TotalBayar        int
	PoinDidapat       int
	Promo             []PemakaianPromo
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// jatahB2G1 menyimpan jatah item gratis untuk satu promo BUY2_GET1 pada satu
// kategori target.
type jatahB2G1 struct {
	promo      *Promo
	kategoriID int
	sisa       int
}

// hitungJatahB2G1 menghitung berapa item gratis yang entitle tiap promo
// BUY2_GET1, dihitung dari total qty per kategori target.
func hitungJatahB2G1(items []Item, promos []Promo) []jatahB2G1 {
	qtyKategori := make(map[int]int)
	for _, it := range items {
		qtyKategori[it.KategoriID] += it.Qty
	}

	var out []jatahB2G1
	for i := range promos {
		p := &promos[i]
		if p.Jenis != "BUY2_GET1" {
			continue
		}
		kategori := make([]int, 0, len(p.KategoriIDs))
		for k, ok := range p.KategoriIDs {
			if ok {
				kategori = append(kategori, k)
			}
		}
		sort.Ints(kategori)
		for _, k := range kategori {
			if n := qtyKategori[k] / 3; n > 0 {
				out = append(out, jatahB2G1{promo: p, kategoriID: k, sisa: n})
			}
		}
	}
	return out
}

// Hitung menghitung subtotal, diskon promo kombinasi, penukaran poin (maks 50%),
// total bayar akhir, serta perolehan poin baru (Gold 1.5x).
// Jika voucher != nil, promo POTONGAN_MIN_BELANJA tidak diterapkan (aturan bentrok).
func Hitung(items []Item, promos []Promo, voucher *Promo, saldoPoin, poinDiminta int, tingkat string) Hasil {
	var h Hasil
	pakai := make(map[int]*PemakaianPromo)
	var urutan []int

	catat := func(p Promo, d int) {
		if d <= 0 {
			return
		}
		if _, ok := pakai[p.ID]; !ok {
			pakai[p.ID] = &PemakaianPromo{PromoID: p.ID, Jenis: p.Jenis}
			urutan = append(urutan, p.ID)
		}
		pakai[p.ID].Diskon += d
	}

	// Jatah gratis BUY2_GET1 dihitung per kategori, bukan per baris item,
	// sehingga 3 item dari kategori sama (mis. 2 Kopi + 1 Americano) tetap
	// memberi 1 item gratis.
	jatah := hitungJatahB2G1(items, promos)

	// 1. Subtotal + diskon level produk (BUY2_GET1 & PERSENTASE_PRODUK)
	for _, it := range items {
		bruto := it.Harga * it.Qty
		h.Subtotal += bruto
		diskon := 0
		qtyBayar := it.Qty

		// BUY2_GET1: tiap kelipatan 3 item di kategori target, 1 item gratis
		for i := range jatah {
			j := &jatah[i]
			if j.kategoriID != it.KategoriID || j.sisa <= 0 {
				continue
			}
			gratis := j.sisa
			if gratis > it.Qty {
				gratis = it.Qty
			}
			j.sisa -= gratis
			d := gratis * it.Harga
			diskon += d
			qtyBayar -= gratis
			catat(*j.promo, d)
			break
		}

		// PERSENTASE_PRODUK: pilih persentase terbesar untuk produk target
		var terbaik *Promo
		for i := range promos {
			p := promos[i]
			if p.Jenis == "PERSENTASE_PRODUK" && p.ProdukIDs[it.ProdukID] &&
				(terbaik == nil || p.Nilai > terbaik.Nilai) {
				terbaik = &promos[i]
			}
		}
		if terbaik != nil {
			d := qtyBayar * it.Harga * terbaik.Nilai / 100
			// Diskon tidak boleh melebihi harga item yang dibayar.
			if maks := qtyBayar * it.Harga; d > maks {
				d = maks
			}
			diskon += d
			catat(*terbaik, d)
		}

		subtotalItem := bruto - diskon
		if subtotalItem < 0 {
			subtotalItem = 0
		}

		hi := HasilItem{
			Item:         it,
			DiskonTotal:  diskon,
			SubtotalItem: subtotalItem,
		}
		if it.Qty > 0 {
			// Bulatkan ke atas supaya (harga - diskon_satuan) * qty tidak
			// pernah melebihi subtotal_item yang disimpan.
			hi.DiskonSatuan = (diskon + it.Qty - 1) / it.Qty
		}
		h.Items = append(h.Items, hi)
		h.DiskonProduk += diskon
	}

	setelahProduk := h.Subtotal - h.DiskonProduk

	// 2. Promo level transaksi: VOUCHER atau POTONGAN_MIN_BELANJA (tidak boleh digabung)
	if voucher != nil {
		d := minInt(voucher.Nilai, setelahProduk)
		h.DiskonTransaksi = d
		catat(*voucher, d)
	} else {
		var terbaik *Promo
		for i := range promos {
			p := promos[i]
			if p.Jenis == "POTONGAN_MIN_BELANJA" && h.Subtotal >= p.MinimalBelanja &&
				(terbaik == nil || p.Nilai > terbaik.Nilai) {
				terbaik = &promos[i]
			}
		}
		if terbaik != nil {
			d := minInt(terbaik.Nilai, setelahProduk)
			h.DiskonTransaksi = d
			catat(*terbaik, d)
		}
	}

	h.TotalDiskon = h.DiskonProduk + h.DiskonTransaksi
	h.TotalSetelahPromo = h.Subtotal - h.TotalDiskon

	// 3. Penukaran poin: maksimal 50% dari total belanja setelah promo
	if poinDiminta > 0 && saldoPoin > 0 {
		maksPoin := (h.TotalSetelahPromo / 2) / NilaiPoin
		h.PoinDipakai = minInt(poinDiminta, minInt(saldoPoin, maksPoin))
		h.PotonganPoin = h.PoinDipakai * NilaiPoin
	}
	h.TotalBayar = h.TotalSetelahPromo - h.PotonganPoin

	// 4. Perolehan poin baru: 1 poin per Rp10.000 dari total belanja setelah
	//    potongan promo (Gold 1.5x). Basisnya bukan total yang dibayar,
	//    supaya menukar poin tidak ikut mengurangi poin baru yang diperoleh.
	poin := h.TotalSetelahPromo / KelipatanPoin
	if tingkat == "GOLD" {
		poin = poin * 3 / 2
	}
	h.PoinDidapat = poin

	for _, id := range urutan {
		h.Promo = append(h.Promo, *pakai[id])
	}
	return h
}
