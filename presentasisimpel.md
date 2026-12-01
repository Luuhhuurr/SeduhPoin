# Presentasi Lingkup 6 — LUHUR
### Laporan Promo, Poin, dan Member (Halaman `/laporan`)

> **Cara pakai file ini:** bagian **1–7** adalah naskah yang langsung bisa Anda bacakan ke dosen. Bagian **8** adalah catatan teknis + daftar pertanyaan yang mungkin muncul, dan **9–11** adalah daftar file untuk ditampilkan saat demo. Teks dalam tanda kurung `[...]` adalah petunjuk tindakan, bukan untuk dibaca.

---

## 1. Pembuka (bacaan)

Selamat pagi, Pak/Bu. Saya **[nama Anda]**, dari kelompok SeduhPoin. Pada kesempatan ini saya akan mempresentasikan **[Lingkup 6]**, yaitu **halaman laporan analitik** untuk Admin atau pemilik kedai kopi Seduh.

Sebelum masuk ke detail teknis, saya ingin menjelaskan seperti ini: **pemilik** kedai kopi itu hanya punya satu layar kasir dan satu aplikasi kasir. Dia tidak tahu promo mana yang beneran menyedot uang, dia tidak tahu berapa banyak dia masih owe ke member dalam bentuk poin, dan dia tidak tahu apakah program loyalitasnya berkembang atau mandek. **Halaman laporan yang saya buat menjawab tiga pertanyaan itu.**

---

## 2. Apa yang Saya Kerjakan (bacaan)

Jadi yang saya kerjakan ada tiga bagian.

Pertama, **tiga laporan wajib** yang diminta di soal.

Kedua, **fitur pendukung** supaya laporan bisa dipakai: filter per cabang dan per bulan, tombol ekspor ke CSV, dan tombol cetak.

Ketiga, **pengaman akses**. Laporan ini cuma boleh dibuka Admin. Kasir dan Member kalau membuka halaman ini akan dapat **403 Forbidden**. Dan ini dilakukan di sisi server, bukan cuma dengan menyembunyikan tombol di tampilan.

---

## 3. Tiga Laporan (bacaan)

### Laporan 1 — Biaya Realisasi Setiap Promo

Ini menjawab: **"Bu, promo ini mahal nggak?"**

Di bagian ini ada empat angka utama. Yang paling penting adalah **Total Biaya Promo** — total rupiah diskon yang benar-benar keluar dari kas kedai. Lalu ada rincian per promo: kode promo, berapa kali dipakai, dan berapa rupiah biayanya. Terakhir, ada kolom **Porsi Biaya** dalam persen — jadi kelihatan promo mana yang paling besar menyerap budget diskon.

Yang perlu saya tunjukkan di sini adalah **cara menghitungnya**, karena ini bukan sekadar hitungan kali.

> `[tunjuk layar tabel transaksi_promo di phpMyAdmin]`

Jadi saya tidak menghitung biaya promo dengan mengalikan "promo dipakai berapa kali" dengan "nilai promo". Cara itu **salah**, dan alasannya begini: kolom `nilai` itu **parameter promo**, bukan rupiah. Untuk promo diskon 10 persen, nilai di sana adalah `10`, yang berarti sepuluh persen. Kalau dikali jumlah pemakaian, hasilnya Rp10 — padahal diskon aslinya bisa Rp45.000. Untuk promo beli 2 gratis 1, nilainya `1`, yang artinya "satu item gratis" — harus dikonversi jadi harga barang.

Jadi cara itu cuma benar untuk **dua dari empat** jenis promo. Karena itu saya bikin satu tabel ledger namanya **`transaksi_promo`**. Aturannya satu baris satu pemakaian promo, dan di dalamnya disimpan **rupiah diskon yang benar-benar dipotong saat itu**. Jadi angkanya langsung benar, untuk semua jenis promo, tanpa perlu diterjemahkan ulang.

### Laporan 2 — Poin yang Masih Berlaku & Nilai Rupiahnya

Ini menjawab: **"Bu, berapa banyak hutang poin kita?"**

Di sini ada tiga angka: total member yang punya poin, total poin aktif, dan **nilai rupiah poin** — karena satu poin itu bernilai Rp1.000.

Yang menarik dari laporan ini ada di detailnya. Ada rincian **per member**: nomor member, tingkatnya Silver atau Gold, total poin, nilai rupiah, dan **tanggal kedaluwarsa terdekat**. Kenapa tanggal itu penting? Karena member yang poinnya mau habis dalam waktu dekat itu target paling bagus buat program retensi — harus dikejar sebelum hangus.

Ada juga rincian **per cabang asal**, supaya tahu liabilitas poin itu terpusat ke cabang mana.

> `[tunjuk layar baris "Tanpa Atribusi Cabang"]`

Nah, ada satu baris yang menarik di sini: **"Tanpa Atribusi Cabang"**. Itu poin dari data awal atau impor yang memang **tidak punya transaksi sumber**, jadi secara fisik mustahil diketahui asalnya cabang mana. Kalau dipaksa masuk ke cabang sini atau sana, itu data palsu. Jadi solusinya: kalau filter "semua cabang", poin itu tetap dihitung supaya hutang total kedai tidak hilang, tapi ditampilkan sebagai baris terpisah. Kalau difilter ke satu cabang, baris ini **hilang**, karena memang bukan hutannya cabang itu.

### Laporan 3 — Perkembangan Jumlah Member per Tingkat

Ini menjawab: **"Bu, program loyalitas kita tumbuh atau nggak?"**

Ada dua bagian. Yang pertama, **distribusi** member Silver versus Gold, lengkap dengan porsi persennya. Yang kedua, **grafik batang pertumbuhan member baru 12 bulan terakhir**, plus tabel rekap pertubuhan.

> `[tunjuk grafik batang]`

Ada satu hal teknis di grafik ini yang saya mau jelaskan, karena ini yang sering bikin bug. Kalau saya hanya melakukan **group by bulan** di SQL, bulan yang sepi **hilang** dari grafik. Misalnya ada 12 bulan tapi member baru cuma muncul di 4 bulan, SQL cuma balikin 4 baris — 8 bulan sepi hilang, sumbu-x jadi tidak lengkap, dan grafiknya menyesatkan seperti seolah-olah nggak ada periode sepi.

Jadi sumbu 12 bulan saya bangun di **Go**, bukan dari SQL. SQL cuma ambil data, lalu dicocokkan ke sumbu itu. Hasilnya bulan sepi tetap tampil sebagai batang kosong. Jadi grafiknya **jujur** — menunjukkan periode sepi, bukan menutupinya.

---

## 4. Filter, Ekspor, Cetak (bacaan)

Sekarang bagian pendukungnya.

**Filter** ada dua: cabang, dan periode. Keduanya bisa dipakai sendiri atau digabung. Dan ini prinsip yang saya pakai — kalau parameter filternya rusak, misalnya user mengetik bulan "2026-13" yang tidak ada, **sistem mengabaikannya, bukan error**. Satu parameter rusak tidak boleh membuat seluruh halaman tidak bisa dibuka.

**Ekspor CSV** — tiga jenis laporan bisa diunduh. Yang saya jaga: file CSV pakai filter yang **sama persis** dengan yang tampil di layar, dan dipanggil dari **fungsi yang sama**, jadi isinya dijamin identik dengan layar, bukan dihitung ulang secara terpisah. Ditambah satu hal kecil tapi penting: file CSV saya beri **BOM UTF-8**. Karena Excel di Indonesia, terutama versi lama, tanpa BOM menganggap file sebagai ANSI — karakter Indonesia jadi berantakan dan simbol rupiah salah baca.

**Cetak** — tombolnya memanggil dialog cetak browser, dan rapinya hasil cetak diatur pakai CSS `@media print`: sidebar dan tombol disembunyikan, tabel dijaga agar tidak terpotong antar halaman, dan grafik batangnya diberi garis biar tetap kelihatan waktu dicetak hitam-putih.

---

## 5. Pertahanan Akses (bacaan)

Ini bagian yang saya anggap penting, Pak/Bu.

Semua halaman laporan dilindungi **middleware** `RequireRole("ADMIN")` di sisi server. Jadi bukan sekadar menu-nya disembunyikan dari kasir — kalau kasir mengetik URL-nya langsung, server memang menolak.

> `[tunjuk browser]`

Loginya begini: menyembunyikan tombol itu **kemudahan**, bukan keamanan. Keamanan itu ada di server. Dan ini berlaku juga untuk file CSV-nya — bukan cuma halaman HTML-nya yang dikunci, tapi endpoint unduhnya juga.

---

## 6. Cara Kerja Data-nya (bacaan, versi singkat)

>`[tunjuk diagram alur di layar atau gambar sketsa]`

Alurnya: kasir melakukan transaksi di terminal POS, dan **di dalam satu transaksi database** yang sama, sistem menyimpan transaksi, detail itemnya, ledger biaya promo, dan poin member yang diperoleh. Kalau salah satu gagal, semuanya **rollback** — tidak ada data setengah jadi.

Yang paling penting di sini: **hanya ada satu tempat di seluruh aplikasi yang boleh menulis ke ledger `transaksi_promo`**, yaitu di proses simpan transaksi. Dan di level database-nya ada dua pengaman lagi: ada **unique key**, jadi satu promo tidak mungkin tercatat dua kali dalam satu transaksi; dan ada **cascade**, jadi kalau transaksi dihapus, ledger-nya ikut terhapus dan tidak tertinggal baris yatim.

Efeknya: **angka di laporan tidak mungkin menyimpang dari transaksi.** Laporan bukan menebak, laporan mencatat.

---

## 7. Penutup (bacaan)

Jadi ringkasannya.

Saya membangun **halaman `/laporan` khusus Admin** yang memuat tiga laporan wajib: **biaya realisasi tiap promo**, **poin aktif beserta nilai rupiahnya**, dan **perkembangan jumlah member per tingkat** — plus filter, ekspor CSV, dan cetak.

Dan keputusan desain paling penting yang saya ambil adalah **membuat ledger `transaksi_promo`**. Alasannya, kalau biaya promo dihitung dari "terpakai kali nilai", angkanya **salah untuk setengah dari jenis promo** yang ada. Dengan ledger, laporan mencatat rupiah diskon yang benar-benar terjadi, ditulis secara atomik bersama transaksi, jadi angkanya otomatis akurat dan otomatis konsisten dengan pembatalan.

Saya juga menemukan dan memperbaiki beberapa **bug** di luar lingkup saya sendiri, di antaranya: form edit promo yang **kehilangan target produk** kalau promo itu punya beberapa produk target — jadi sekarang satu promo bisa menunjuk banyak produk sekaligus; perhitungan poin kasir di layar POS yang **tidak sama** dengan aturan di server; dan diskon persentase yang bisa melebihi harga barang. Itu saya perbaiki karena kalau angka di laporan saya benar tapi datanya masuk dari sistem yang salah, laporan itu jadi benar palsu.

Terima kasih atas perhatiannya, Pak/Bu. Saya siap menerima pertanyaan.

---

---

# CATATAN TAMBAHAN (bacaan hanya kalau ditanya lebih jauh)

## 8. Kemungkinan Pertanyaan Dosen & Jawaban Singkat

**T. "Kenapa tidak pakai `promo.terpakai * promo.nilai` saja? Kan lebih gampang?"**
> Karena `nilai` itu parameter, bukan rupiah. Untuk diskon 10 persen, nilainya `10`, dan `10 × 5 kali pakai = Rp50` — padahal diskon aslinya bisa ratusan ribu. Rumus itu cuma benar untuk 2 dari 4 jenis promo. Karena itu saya buat ledger yang menyimpan rupiah diskon aktual.

**T. "Kenapa ledger-nya tabel terpisah, bukan kolom JSON di tabel transaksi?"**
> Tiga alasan. **Normalisasi** — satu transaksi bisa pakai beberapa promo sekaligus (diskon produk + beli 2 gratis 1 + voucher), dan tiap promo punya nominal berbeda, jadi tiap pemakaian butuh barisnya sendiri. **Agregasi** — SQL bisa langsung `group by promo_id` untuk laporan biaya; kalau JSON harus di-parse di aplikasi. **Konsistensi** — sudah ada pola `transaksi_item` untuk detail item, ledger promo mengikuti pola yang sama.

**T. "Bagaimana menjamin angkanya tidak menyimpang?"**
> Tiga lapis. (1) Satu-satunya tempat yang menulis ledger adalah proses simpan transaksi, dan selalu di dalam `db.BeginTx` yang sama — kalau satu insert gagal, semuanya rollback. (2) Di level database ada unique key supaya promo tidak bisa tercatat dua kali dalam satu transaksi, dan cascade supaya tidak ada ledger tanpa transaksi induk. (3) Pembatalan transaksi **tidak menghapus** ledger, tapi mengubah status transaksinya jadi `DIBATALKAN`, dan laporan memfilter `status = 'SELESAI'` — jadi transaksi batal otomatis tidak terhitung.

**T. "Kenapa transaksi yang dibatalkan tidak dihitung? Kenapa filter-nya di dalam JOIN, bukan di luar?"**
> Justru itu yang penting: filter `status = 'SELESAI'` **wajib** di dalam subquery. Kalau ditaruh di luar, baris ledger dari transaksi yang dibatalkan tetap ikut ter-join, dan `sum(diskon)`-nya ikut menjumlahkan diskon yang sudah dibatalkan — hasilnya over-hitung. Menaruh filter di dalam subquery memastikan agregasi hanya menghitung yang valid.

**T. "Kenapa syarat `sisa > 0` itu penting di laporan poin?"**
> Karena batch poin yang **sudah habis ditukar** masih berstatus AKTIF dengan `sisa = 0`. Kalau cuma dicek status dan belum kedaluwarsa, poin yang sudah dibayar ke member ikut terhitung — hutang poin jadi over-hitung. `sisa > 0` memastikan hanya saldo yang benar-benar masih jadi kewajiban kedai.

**T. "Kenapa poin tanpa cabang asal tidak bisa diatribusikan?"**
> Karena batch itu dibuat tanpa transaksi sumber, jadi tidak ada `cabang_id` yang bisa dicari. Secara fisik mustahil diketahui. Kalau dipaksa masuk ke cabang mana pun, itu data palsu. Jadi: tetap dihitung sebagai hutang total kedai, tapi ditampilkan terpisah sebagai "Tanpa Atribusi Cabang", dan dikeluarkan kalau difilter ke satu cabang.

**T. "Kenapa urutan Silver/Gold ditentukan di Go, bukan di SQL?"**
> Karena `group by` di MySQL tidak menjamin urutan hasil — bisa urut acak atau ikut urutan internal. Menentu urut GOLD → SILVER di Go pakai `sort.SliceStable` bikin tampilan konsisten di tiap render, penting untuk laporan yang dicetak dan dibandingkan antar periode.

**T. "Kenapa handler dan repository dipisah?"**
> Arsitektur layered yang dipakai proyek: `handler` urus HTTP, `repository` urus SQL, `model` buat DTO, plus package `internal/kalkulasi` untuk logika bisnis murni tanpa query. Handler tidak pernah nulis SQL, repository tidak tahu soal HTTP. Pola yang sama dipakai anggota lain, jadi konsisten.

**T. "Kenapa modul laporan tidak ikut hitung diskonnya sendiri?"**
> Pemisahan tanggung jawab. Perhitungan diskon — termasuk aturan bentrok voucher dan promo kombinasi — milik Lingkup 3 di package `internal/kalkulasi`, yang sudah punya unit test sendiri. Modul saya **konsumen** dari hasil itu: catat nominalnya ke ledger, lalu agregasi jadi laporan. Jadi tidak ada aturan bisnis yang tertulis dua kali, dan angka laporan dijamin sama dengan yang terpotong di struk kasir.

**T. "Bagaimana testingnya?"**
> Manual dengan skenario: transaksi pakai 4 jenis promo, pembatalan transaksi, filter cabang dan periode termasuk kombinasi, filter tidak valid, ekspor 3 CSV, login kasir/member untuk cek 403, dan cetak PDF. Plus `go build`, `go vet`, `go test` semuanya lolos. Pengujian menemukan satu bug di modul saya sendiri — baris "Tanpa Atribusi Cabang" tetap muncul bernilai Rp0 saat filter cabang aktif — dan itu sudah diperbaiki.

**T. "Apa tantangan terbesarnya?"**
> Akurasi laporan biaya promo. Sumber naif menghasilkan angka keliru untuk promo persentase dan beli 2 gratis 1, dan tidak bisa membedakan transaksi batal. Solusinya ledger `transaksi_promo` yang mencatat rupiah aktual, ditulis atomik bersama transaksi, lalu diagregasi dengan filter di dalam subquery. Tantangan kedua, grafik pertumbuhan member yang bulan kosongnya hilang — diselesaikan dengan membangun sumbu bulan di Go.

**T. "Kalau dua admin buka halaman laporan bareng?"**
> Tidak ada masalah. Halaman laporan itu read-only, seluruh operasinya cuma `SELECT`. Tidak ada lock, tidak ada race condition.

---

## 9. File yang Perlu Dibuka Saat Demo

| Urutan | File / Lokasi | Untuk menjelaskan |
| :--- | :--- | :--- |
| 1 | Halaman `/laporan` (browser) | Empat KPI, tiga laporan, grafik |
| 2 | `templates/laporan.html` | Filter, tombol ekspor & cetak, CSS `@media print` |
| 3 | `internal/repository/laporan.go` | Query tiga laporan |
| 4 | `internal/repository/transaksi.go` | Penulisan ledger `transaksi_promo` |
| 5 | `db/schema.sql` — bagian `CREATE TABLE transaksi_promo` | Unique key & cascade |
| 6 | phpMyAdmin → tabel `transaksi_promo` | Bukti ledger terisi nyata |
| 7 | `internal/handler/laporan.go` | Parsing filter & penulis CSV |

## 10. Kredensial Demo

| Peran | Email | Password | Halaman |
| :--- | :--- | :--- | :--- |
| Admin | `admin@seduhkopi.com` | `admin123` | `/laporan` |
| Kasir | `kasir@seduhkopi.com` | `kasir123` | buka `/laporan` → harus **403** |
| Member | `member@seduhkopi.com` | `member123` | buka `/laporan` → harus **403** |

## 11. Checklist Demo

- [ ] Buka `/laporan` sebagai Admin → 4 KPI tampil
- [ ] Filter cabang → angka berubah
- [ ] Filter periode → grafik dan tabel ikut berubah
- [ ] Ketik periode tidak valid (mis. `2026-13`) → **diabaikan, tidak error**
- [ ] Tunjukkan tabel `transaksi_promo` di phpMyAdmin
- [ ] Ekspor CSV → buka di Excel, cek karakter Indonesia terbaca
- [ ] Klik cetak → preview bersih tanpa sidebar
- [ ] Login sebagai Kasir → buka `/laporan` → **403 Forbidden**
- [ ] Tunjukkan baris "Tanpa Atribusi Cabang" (mode Semua Cabang)

---

*Disusun oleh LUHUR untuk presentasi tugas kelompok — Sistem Informasi Manajemen: Kedai Kopi Seduh (SeduhPoin).*
