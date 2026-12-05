# Naskah Demo Presentasi — LUHUR (Lingkup 6)
### Durasi 10–15 menit · Halaman `/laporan`

> **Cara pakai:** ini naskah *run-of-show*, bukan teks bacaan panjang. Yang Anda ucapkan ringkas sesuai tiap langkah; kalimat lengkap untuk bagian 1–7 ada di `presentasisimpel.md`, dan jawaban Q&A di bagian 8 file itu.
>
> **Semua angka di bawah sudah diverifikasi live** terhadap database `seduhpoin` saat ini (Maret–Desember 2026). Kalau Anda menambah transaksi baru sebelum presentasi, angka KPI berubah — beware: cek ulang halaman `/laporan` 5 menit sebelum presentasi dan sesuaikan yang bertanda ⚠️.

---

## 0. Persiapan (kerjakan 15 menit sebelum presentasi)

| # | Langkah | Cara |
| :--- | :--- | :--- |
| 1 | Nyalakan Apache + MySQL + aplikasi | Klik dua kali `JALANKAN.bat` di root proyek. Tunggu baris `server jalan di :8080`. **Penting:** `JALANKAN.bat` memilih port otomatis (8080 → 8081 → 8082, sesuai mana yang kosong) dan **ikut URL yang tercetak di jendela konsol**, jangan diasumsikan selalu 8080. |
| 2 | Cek phpMyAdmin | Browser → `http://localhost/phpmyadmin` → harus muncul, bukan "Not Found". Klik database `seduhpoin` → tabel `transaksi_promo`. |
| 3 | Cek halaman laporan | `http://localhost:8080/laporan` → 4 KPI harus tampil: **Rp143.200 / 1058 / Rp1.058.000 / 4** |
| 4 | Siapkan tab browser | Tab 1 = `/laporan`, Tab 2 = phpMyAdmin (tab `transaksi_promo`), Tab 3 = editor VS Code (file `internal/repository/laporan.go`) |
| 5 | Logout dulu | Jangan sampai sesi sisa dari role lain nyangkut. Login ulang sebagai Admin saat presentasi. |
| 6 | Kredensial | Admin `admin@seduhkopi.com` / `admin123` · Kasir `kasir@seduhkopi.com` / `kasir123` |

> **Catatan WSL:** kalau `localhost/phpmyadmin` 404 atau aplikasi error `Access denied`, WSL mengambil alih port 80/3306. `JALANKAN.bat` sudah menghentikan keduanya secara otomatis, jadi cukup klik ulang. Kalau tetap bermasalah, jalankan manual:
> `wsl -u root -e systemctl stop apache2` dan `wsl -u root -e systemctl stop mysql`, lalu ulangi langkah 1.

---

## 1. Pembuka — 1 menit

> `[tidak buka aplikasi dulu — bicara ke audiens]`

**"Selamat pagi, Pak/Bu. Saya LUHUR, dari kelompok SeduhPoin. Saya mempresentasikan Lingkup 6 — halaman Laporan Analitik untuk Admin kedai kopi Seduh.**

**Pemilik kedai punya satu layar kasir. Tapi dia tidak tahu promo mana yang benar-benar menyedot uang, berapa banyak dia masih owe ke member dalam bentuk poin, dan apakah program loyalitasnya tumbuh atau mandek. Tiga pertanyaan itu yang dijawab halaman yang saya buat.**"

---

## 2. Tunjukkan 4 KPI — 1 menit

> `[buka http://localhost:8080/laporan, login Admin]`

**"Ini halaman `/laporan`. Empat angka di atas:**

| KPI | Nilai sekarang | Arti |
| :--- | :--- | :--- |
| Total Biaya Realisasi Promo | **Rp143.200** | 11 kali promo terpakai — diskon yang benar-benar keluar dari kas |
| Total Poin Aktif Beredar | **1.058** | dari 4 member yang punya poin |
| Nilai Rupiah Liabilitas Poin | **Rp1.058.000** | 1 poin = Rp1.000 potongan |
| Total Member Aktif | **4** | Gold 2 · Silver 2 |

**Angka paling penting justru yang kedua dan ketiga: Rp1.058.000 itu hutang kedai ke member — kalau member datang menukarnya, uang itu harus ada. Jadi ini bukan angka vanity, ini liabilitas.**"

---

## 3. Laporan 1 — Biaya Realisasi Promo — 3 menit (bagian terpenting)

> `[scroll ke tabel "Biaya Realisasi Setiap Promo"]`

**"Tabel pertama: biaya realisasi setiap promo. Ada kode promo, jenis, jumlah pakai, rupiah biayanya, dan porsi biaya dalam persen.**

**Totalnya Rp143.200 dari 11 pemakaian. Perhatikan baris paling atas: `PROMO-VOUCHER-20K` — Rp40.000, 27% dari seluruh budget diskon. Promo paling mahal bukan diskon terbesar, tapi yang paling sering dipakai.**"

> `[KUNCI: buka tab phpMyAdmin → tabel transaksi_promo]`

**"Sekarang bagian yang paling saya jagakan: CARA hitungnya. Kenapa tidak pakai `promo.terpakai × promo.nilai` saja?**

**Karena `nilai` itu parameter, bukan rupiah. Untuk diskon 10%, `nilai` = `10`. Dikali 5 kali pakai = Rp50 — padahal diskon aslinya bisa ratusan ribu. Untuk beli 2 gratis 1, `nilai` = `1` yang artinya 'satu item gratis', harus dikonversi ke harga barang. Rumus itu cuma benar untuk 2 dari 4 jenis promo.**

**Jadi saya bikin tabel ledger, `transaksi_promo`. Satu baris = satu promo dipakai pada satu transaksi, dan isinya rupiah diskon yang benar-benar dipotong. [tunjuk phpMyAdmin] Lihat — ini 12 baris, satu per pemakaian promo, kolom diskonnya sudah rupiah asli. Jadi angkanya benar untuk semua jenis promo tanpa diterjemahkan ulang.**"

> `[kembali ke halaman laporan, tunjuk kolom "Porsi Biaya"]`

**"Kolom porsi ini memberi gambaran: promo mana yang menyerap budget. Diskon persentase 20% ternyata cuma 17,6% — karena nilainya kecil per transaksi, tapi sering dipakai.**"

---

## 4. Laporan 2 — Poin Aktif — 2,5 menit

> `[scroll ke "Rincian Poin per Member"]`

**"Laporan kedua: poin yang masih berlaku dan nilai rupiahnya. Ada 1.058 poin dari 4 member, masing-masing dengan tingkat dan tanggal kedaluwarsa terdekat.**

**Tanggal kedaluwarsa itu penting secara bisnis: member yang poinnya mau hangus dalam waktu dekat itu target retensi paling bagus — harus dikejar sebelum hangus.**"

> `[scroll ke "Sebaran Liabilitas Poin per Cabang"]`

**"Di sini per cabang: Pusat 40 poin, Timur 27, Barat 28. Terus ada baris yang menarik — [tunjuk baris] "Tanpa Atribusi Cabang" 963 poin.**

** itu poin dari data awal/impor yang memang tidak punya transaksi sumber, jadi secara fisik mustahil diketahui asalnya cabang mana. Kalau dipaksa masuk ke cabang sini atau sana, itu data palsu. Jadi solusinya: di mode 'Semua Cabang' tetap dihitung supaya hutang total kedai tidak hilang, tapi ditampilkan terpisah. Kalau difilter ke satu cabang, baris ini hilang — karena memang bukan hutannya cabang itu.**"

> `[demo cepat: ketik URL /laporan?cabang=1]`

**"Ini buktinya [tunjuk layar]: filter ke Seduh Pusat — total biaya jadi Rp43.000, dan baris 'Tanpa Atribusi Cabang' tidak ada lagi.**"

---

## 5. Laporan 3 — Perkembangan Member — 2 menit

> `[scroll ke grafik batang + tabel bulan]`

**"Laporan ketiga: perkembangan jumlah member per tingkat. Ada distribusi Silver versus Gold, dan grafik batang member baru 12 bulan terakhir.**

**Di sini ada satu keputusan teknis yang saya mau jelaskan, karena ini yang gampang jadi bug. Kalau cuma `GROUP BY bulan` di SQL, bulan yang sepi HILANG dari grafik. Lihat tabel saya: 12 baris — Jan 0, Feb 0, Mar 1, Apr 0, Mei 1…**

> `[tunjuk baris Apr 2026 = 0]`

**'April 2026 nol member. Kalau sumbunya hilang, grafiknya seolah-olah nggak ada periode sepi — dan itu kwartal yang menyesatkan.**

**Jadi sumbu 12 bulan saya bangun di Go, bukan dari SQL. SQL cuma ambil data, lalu dicocokkan ke sumbu itu. Hasilnya bulan sepi tetap tampil sebagai batang kosong. Grafiknya jujur.**"

**"Dan ini poin soal tier: urutan Gold lalu Silver saya tentukan di Go, bukan mengandalkan `group by` MySQL — karena `group by` tidak menjamin urutan hasil, bisa berubah-ubah tiap render. Untuk laporan yang dicetak dan dibandingkan antar periode, itu harus konsisten.**"

---

## 6. Filter, Ekspor CSV, Cetak — 2 menit

**"Sekarang bagian pendukungnya."**

> `[demo filter periode]`

**"Filter ada dua: cabang dan periode, bisa dipakai sendiri atau digabung. Prinsip saya: satu parameter rusak harus diabaikan, bukan error."**

> `[ketik /laporan?periode=2026-13 di address bar]`

**"Bukti: periode `2026-13` — bulan yang nggak ada — **diabaikan**, angka tetap Rp143.200, halaman tetap normal. Satu input rusak tidak boleh membuat seluruh halaman mati.**"

> `[kembalikan ke /laporan tanpa filter, klik tombol Ekspor CSV]`

**"Ekspor CSV: tiga laporan bisa diunduh. Dua hal yang saya jaga. Pertama, file CSV pakai filter yang sama persis dengan yang tampil di layar dan dipanggil dari fungsi yang sama — jadi isinya dijamin identik, bukan dihitung ulang terpisah. Kedua, file saya beri BOM UTF-8, karena Excel Indonesia terutama versi lama tanpa BOM menganggap file ANSI dan karakter Indonesia jadi berantakan.**"

> `[klik Cetak, tampilkan preview]`

**"Tombol cetak memanggil dialog print, dan rapinya diatur pakai CSS `@media print` — sidebar dan tombol disembunyikan, tabel dijaga tidak terpotong antar halaman, grafik diberi garis biar tetap kelihatan waktu dicetak hitam-putih.**"

---

## 7. Keamanan — 1,5 menit

> `[logout, login sebagai kasir, buka /laporan]`

**"Terakhir, pertahanan akses. Semua halaman laporan dilindungi middleware `RequireRole("ADMIN")` di sisi server."**

> `[tunjuk layar 403 Forbidden]`

**"Jadi saya login sebagai Kasir dan buka `/laporan` — server menolak dengan 403 Forbidden. Bukan karena tombolnya disembunyikan. Kalau kasir ketik URL-nya langsung, tetap ditolak.**

**Loginya: menyembunyikan tombol itu kemudahan, bukan keamanan. Dan ini berlaku juga untuk endpoint unduh CSV-nya — bukan cuma HTML yang dikunci.**"

> `[login ulang sebagai Admin]`

---

## 8. Penutup — 1 menit

**"Jadi ringkasannya. Saya membangun halaman `/laporan` khusus Admin dengan tiga laporan wajib — biaya realisasi tiap promo, poin aktif beserta nilai rupiahnya, dan perkembangan member per tingkat — plus filter, ekspor CSV, dan cetak, dengan proteksi 403 di sisi server.**

**Keputusan desain paling penting yang saya ambil adalah membuat ledger `transaksi_promo`. Kalau biaya promo dihitung dari 'terpakai kali nilai', angkanya salah untuk setengah jenis promo yang ada. Dengan ledger, laporan mencatat rupiah diskon yang benar-benar terjadi, ditulis secara atomik bersama transaksi — jadi angkanya otomatis akurat dan otomatis konsisten dengan pembatalan.**

**Saya juga menemukan dan memperbaiki beberapa bug di luar lingkup saya sendiri, di antaranya: form edit promo yang kehilangan target produk kalau promo itu punya beberapa produk target; perhitungan poin di layar POS yang tidak sama dengan aturan di server; dan diskon persentase yang bisa melebihi harga barang. Saya perbaiki itu karena kalau angka di laporan saya benar tapi datanya masuk dari sistem yang salah, laporan itu jadi benar palsu.**

**Terima kasih. Saya siap menerima pertanyaan."**

---

# Cadangan & Pemulihan

## A. Kalau ada yang error saat demo

| Gejala | penyebab | Solusi cepat |
| :--- | :--- | :--- |
| `Access denied for user 'root'@'localhost'` | WSL MariaDB ambil port 3306 | klik ulang `JALANKAN.bat` (otomatis stop WSL) |
| phpMyAdmin "Not Found" | WSL Apache ambil port 80 | klik ulang `JALANKAN.bat` (otomatis stop WSL) |
| Halaman 500 / "database terhubung" gagal | mysqld mati | Jalankan ulang `JALANKAN.bat` |
| `server jalan di :8080` tapi tidak bisa dibuka | port bentrok | tutup tab/app lama, klik ulang `JALANKAN.bat` — ia otomatis cari port kosong berikutnya |
| Login ditolak terus | bukan ADMIN / akun terkunci | akun dikunci 5x percobaan / 15 menit — tunggu 15 menit, pakai `admin@seduhkopi.com` |

## B. Kalau ditanya "kenapa angkanya segini?" — angka acuan

| Angka | Nilai | Asal |
| :--- | :--- | :--- |
| Total biaya promo | Rp143.200 | 11 pemakaian, 5 promo |
| Poin aktif | 1.058 poin = Rp1.058.000 | 4 member, batch 6 bulan |
| Poin tanpa cabang | 963 poin (91%) | data impor, tanpa `transaksi_id` |
| Member | 4 aktif (Gold 2, Silver 2) | tabel `member` |
| Distribusi poin per cabang | Pusat 40 · Timur 27 · Barat 28 | jumlah = 95 + 963 warisan |
| Transaksi demo per bulan | 2026-10: 4 transaksi, Rp42.200 | dipakai saat demo filter periode |

## C. Kalau ditanya: "kenapa tidak pakai `promo.terpakai * promo.nilai`?"

Ringkas: `nilai` = parameter promo, bukan rupiah. Untuk diskon 10% nilainya `10` (10%); untuk B2G1 nilainya `1` (satu item gratis). Rumus itu benar hanya untuk 2 dari 4 jenis promo. Solusinya ledger `transaksi_promo` yang menyimpan rupiah diskon aktual per pemakaian.

## D. Kalau diminta demo tambahan (transaksi baru)

1. Login sebagai **Kasir** → `/kasir/transaksi`.
2. Pilih cabang **Seduh Pusat**, member **MBR-002 Budi Santoso** (Silver), produk **Kopi Susu Gula Aren qty 2** + **Matcha Latte qty 1**.
3. Submit. Hasil yang harus muncul: subtotal Rp58.000 → diskon Rp22.200 → bayar Rp35.800, member dapat 3 poin.
4. Kembali ke `/laporan` sebagai Admin → **⚠️ angka KPI berubah** (Total Biaya Promo naik, Poin Aktif naik). Katakan ke dosen: "ini efek transaksi real-time, angka berubah karena ada transaksi baru."
5. Kalau ingin kembali ke angka semula: buka `/kasir/riwayat` → batalkan transaksi tersebut. Stok, kuota promo, dan poin otomatis dikembalikan, dan laporan kembali ke angka semula (biaya promo tetap Rp143.200 karena transaksi batal tidak dihitung).

> Catatan: transaksi yang dibatalkan tetap tercatat di riwayat dengan status `DIBATALKAN` — dan itu justru bagus untuk demo, karena Anda bisa tunjukkan tabel `transaksi_promo` di phpMyAdmin dengan transaksi berstatus DIBATALKAN yang tidak ikut dihitung laporan.

---

*Disusun oleh LUHUR untuk presentasi tugas kelompok — Sistem Informasi Manajemen: Kedai Kopi Seduh (SeduhPoin).*
