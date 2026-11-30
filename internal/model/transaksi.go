package model

// ItemBelanja adalah satu baris produk dan kuantitas yang dipilih kasir di POS.
type ItemBelanja struct {
	ProdukID int
	Qty      int
}

// AlokasiPoin mencatat batch poin milik member yang dipakai sebuah transaksi
// sehingga pembatalan dapat memulihkan saldo pada batch asalnya.
type AlokasiPoin struct {
	PoinID int
	Jumlah int
}

// TransaksiInput adalah payload penyimpanan transaksi kasir POS. Isinya hanya
// data yang dipilih kasir; seluruh nominal uang dan poin dihitung server.
type TransaksiInput struct {
	CabangID      int
	MemberID      int
	VoucherKode   string
	PoinDigunakan int
	Items         []ItemBelanja
}
