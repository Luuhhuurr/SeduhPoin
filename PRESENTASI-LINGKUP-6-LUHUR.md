# Lingkup 6 — Laporan Promo, Poin, dan Member (Analitik Bisnis)

**Penanggung Jawab:** LUHUR
**NIM:** [isi NIM Anda]
**Modul:** Halaman `/laporan` — khusus **Admin / Pemilik**
**Status:** ✅ Selesai & Teruji

---

## 1. Ringkasan Singkat (Jobdesc)

> **Lingkup 6:** Laporan analitik Admin (`/laporan`): biaya diskon per promo dari ledger `transaksi_promo` (transaksi batal diabaikan), poin aktif & nilai rupiah per member/cabang, pertumbuhan member Silver vs Gold 12 bulan. Filter cabang & periode, ekspor CSV, cetak, akses 403 non-Admin.

---

## 2. Konteks: Mengapa Modul Ini Dibutuhkan

Topik 5 memuat tiga laporan wajib sebagai output sistem:

| Kebutuhan Soal | Dijawab oleh Modul Ini |
| :--- | :--- |
| Laporan biaya setiap promo (total nominal rupiah diskon yang dikeluarkan kedai) | Laporan 1 — Biaya Realisasi Setiap Promo |
| Jumlah poin yang masih berlaku beserta nilainya dalam rupiah (`sisa_poin * 1.000`) | Laporan 2 — Poin yang Masih Berlaku & Nilai Rupiahnya |
| Perkembangan dan distribusi jumlah member per tingkat (Silver vs Gold) | Laporan 3 — Perkembangan Jumlah Member per Tingkat |

Sasaran pengguna: **pemilik kedai** yang perlu melihat apakah promo benar-benar efektif, berapa liabilitas poin yang harus disiapkan, dan bagaimana demografi member berkembang.

---

## 3. Berkas yang Dibuat / Dimodifikasi

| Berkas | Peran |
| :--- | :--- |
| `internal/handler/laporan.go` | Routing `GET /laporan` & `GET /laporan/export.csv`, parsing filter, penulis CSV |
| `internal/repository/laporan.go` | Seluruh query 3 laporan analitik + helper `batasPeriode`, `geserBulan`, `labelBulan` |
| `internal/repository/transaksi.go` | Penulisan ledger `transaksi_promo` (sumber kebenaran Laporan 1) |
| `internal/model/laporan.go` | DTO `LaporanAnalitik`, `FilterLaporan`, dan seluruh struct rincian |
| `internal/model/transaksi.go` | Input transaksi kasir & alokasi promo |
| `templates/laporan.html` | UI: 4 KPI, 3 panel laporan, filter, grafik batang, tombol ekspor & cetak |
| `db/schema.sql` | DDL tabel `transaksi_promo` + seed transaksi & ledger simulasi |
| `db/migrate_laporan.sql` | Migrasi idempotent untuk instalasi lama |
| `cmd/web/main.go` | Pendaftaran route `GET /laporan` + `GET /laporan/export.csv` dengan `adminOnly` |
| `templates/kasir_transaksi.html` | Form kasir POS (sumber input promo yang jadi baris ledger) |

---

## 4. Arsitektur & Alur Data

```
Form Kasir POS (kasir_transaksi.html)  ──►  TambahTransaksiKasir (repository/transaksi.go)
                                                     │
                                     ┌───────────────┴───────────────┐
                                     │ kasir pilih produk (Items)    │ kasir isi subtotal manual
                                     ▼                               ▼
                        prosesTransaksiPOS()                  jalur fallback
                                     │                               │
                                     │  kalkulasi.Hitung()           │
                                     │  (diskon + FEFO poin)         │
                                     └───────────────┬───────────────┘
                                                     │
                                            db.BeginTx  (satu transaksi DB)
                                                     │
              ┌──────────────────────────────────────┼──────────────────────────────┐
              ▼                                      ▼                              ▼
      INSERT transaksi                   INSERT transaksi_promo            INSERT poin_member
      + transaksi_item                    (ledger biaya promo)              (batch poin 6 bulan)
              │                                      │                              │
              │  UPDATE promo.terpakai               │                              │
              │  UPDATE voucher.terpakai             │                              │
              └──────────────────────────────────────┴──────────────────────────────┘
                                                     │
                                              tx.Commit()
                                                     │
                                                     ▼
                        ┌───────────────────────────────────────┐
                        │  GET /laporan  (adminOnly)            │
                        │  LaporanAnalitik(ctx, filter)         │
                        │  ├─ BiayaPromo()     → Laporan 1      │
                        │  ├─ PoinAktif()     → Laporan 2      │
                        │  ├─ DistribusiTier() → Laporan 3a    │
                        │  └─ PertumbuhanMember() → 3b         │
                        └───────────────────────────────────────┘
```

Prinsip: **satu request → satu query agregat per laporan**, seluruh perhitungan porsi/kumulatif dilakukan di Go agar aturan bisnis (urutan tingkat, sumbu bulan kosong) mudah dikontrol.

**Catatan integrasi tim:** nominal diskon yang masuk ke ledger berasal dari package `internal/kalkulasi` (Lingkup 3, Rahma) untuk alur POS lengkap, dan dari alokasi promo yang dikirim kasir untuk alur fallback. Modul Lingkup 6 **tidak menghitung diskon sendiri** — tugasnya hanya mencatat dan mengagregasi diskon yang sudah diputuskan mesin kalkulasi, sehingga angka laporan selalu sama dengan yang terpotong di struk kasir.

---

## 5. Laporan 1 — Biaya Realisasi Setiap Promo

### 5.1 Sumber Data: Ledger `transaksi_promo`

Tabel ledger dibuat khusus untuk Lingkup 6:

```sql
CREATE TABLE transaksi_promo (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    transaksi_id BIGINT UNSIGNED NOT NULL,
    promo_id BIGINT UNSIGNED NOT NULL,
    jenis ENUM('PERSENTASE_PRODUK','POTONGAN_MIN_BELANJA','BUY2_GET1','VOUCHER') NOT NULL,
    diskon INT UNSIGNED NOT NULL DEFAULT 0,   -- rupiah yang benar-benar dipotong
    PRIMARY KEY (id),
    UNIQUE KEY uk_transaksi_promo (transaksi_id, promo_id),
    KEY idx_trxpromo_promo (promo_id),
    CONSTRAINT fk_trxpromo_transaksi FOREIGN KEY (transaksi_id) REFERENCES transaksi(id) ON DELETE CASCADE,
    CONSTRAINT fk_trxpromo_promo FOREIGN KEY (promo_id) REFERENCES promo(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

**Satu baris ledger = satu promo yang benar-benar dipakai pada satu transaksi**, berisi nominal rupiah diskon yang diserap kedai.

Tiga hal yang dijamin DDL di atas:
- `UNIQUE KEY uk_transaksi_promo` → satu promo tidak bisa tercatat dua kali pada transaksi yang sama, jadi tidak mungkin ada diskon ter-count ganda.
- `ON DELETE CASCADE` dari `transaksi` → kalau transaksi dihapus, ledger-nya ikut terhapus, tidak ada baris yatim.
- `ON DELETE RESTRICT` ke `promo` → promo yang sudah pernah dipakai tidak bisa dihapus fisik, sehingga riwayat biaya tidak rusak.

### 5.2 Mengapa Tidak `promo.terpakai * promo.nilai`?

| Jenis promo | Isi `promo.nilai` | Rumus naïf | Kenapa keliru |
| :--- | :--- | :--- | :--- |
| `PERSENTASE_PRODUK` | `10` (artinya 10%) | 10 × 1 pemakaian = Rp10 | Seharusnya 10% × harga produk × qty, bisa Rp45.000 |
| `BUY2_GET1` | `1` (artinya 1 item gratis) | 1 × 1 = Rp1 | Seharusnya harga 1 item penuh (mis. Rp28.000) |
| `POTONGAN_MIN_BELANJA` | rupiah | benar | — satu-satunya yang cocok |
| `VOUCHER` | rupiah | benar | — |

Jadi `terpakai * nilai` hanya benar untuk 2 dari 4 jenis promo. Ledger `transaksi_promo` menyimpan **nilai rupiah aktual**, berlaku untuk semua jenis.

### 5.3 Kontrak Penulisan Ledger (Anti-Simpang)

> **Aturan main:** ledger hanya boleh ditulis oleh alur penyimpanan transaksi di `internal/repository/transaksi.go`, di dalam `db.BeginTx` yang **sama** dengan penyimpanan transaksi.

- Tidak ada endpoint lain yang menyentuh `transaksi_promo`.
- Ada dua jalur penulisan, keduanya di file yang sama dan di dalam satu transaksi DB:
  1. `TambahTransaksiKasir` → `prosesTransaksiPOS()` — alur POS lengkap (kasir memilih produk), nominal diskon dari `kalkulasi.Hitung()`.
  2. `TambahTransaksiKasir` — jalur fallback saat kasir belum memilih produk, nominal diskon dari alokasi promo pada form.
- Kalau `INSERT transaksi_item` / `poin_member` gagal, seluruh transaksi di-`Rollback()` → ledger pun hilang, tidak ada data yatim.
- Validasi tambahan sebelum menulis ledger: promo harus ada, `aktif = 1`, kuota belum habis, kode voucher valid, dan kuota voucher masih tersedia.
- Pembatalan tidak menghapus baris ledger, melainkan mengubah status transaksinya menjadi `DIBATALKAN` — jadi jejak historis tetap ada, tapi tidak ikut dihitung laporan (lihat 5.4).

### 5.4 Query Inti

```sql
SELECT p.kode, p.nama, p.jenis,
       COALESCE(x.jumlah, 0)     AS jumlah_pemakaian,
       COALESCE(x.total_biaya, 0) AS total_biaya
FROM promo p
LEFT JOIN (
    SELECT tp.promo_id,
           COUNT(*) AS jumlah,
           CAST(COALESCE(SUM(tp.diskon), 0) AS SIGNED) AS total_biaya
    FROM transaksi_promo tp
    JOIN transaksi t ON t.id = tp.transaksi_id
    WHERE t.status = 'SELESAI'
      AND (? = 0 OR t.cabang_id = ?)
      AND t.created_at >= ? AND t.created_at < ?
    GROUP BY tp.promo_id
) x ON x.promo_id = p.id
ORDER BY total_biaya DESC, p.kode;
```

**Tiga keputusan desain penting:**

1. **`LEFT JOIN` dari `promo`** → promo yang belum pernah dipakai tetap tampil dengan biaya Rp0, bukan hilang. Pemilik perlu melihat promo yang tidak efektif, bukan cuma yang berhasil.
2. **`t.status = 'SELESAI'` di dalam subquery** → transaksi `DIBATALKAN` tidak dihitung. Filter ini **harus di dalam subquery**; kalau ditaruh di `WHERE` luar, baris ledger dari transaksi batal tetap ter-*join* dan `SUM(diskon)` ikut menjumlahkan diskon yang sudah dibatalkan.
3. **Filter cabang & periode juga di dalam subquery** → agregasi hanya menghitung baris yang lolos filter, bukan memfilter hasil akhir.

Porsi biaya (%) dihitung di Go: `TotalBiaya / TotalBiayaPromo * 100`.

---

## 6. Laporan 2 — Poin yang Masih Berlaku & Nilai Rupiahnya

### 6.1 Definisi Poin Aktif

Poin dianggap "masih berlaku" hanya bila **tiga syarat** terpenuhi:

```sql
WHERE status = 'AKTIF'
  AND kadaluarsa_at > NOW()
  AND sisa > 0
```

- `status = 'AKTIF'` → mengecualikan batch yang di-*void* saat pembatalan transaksi.
- `kadaluarsa_at > NOW()` → masa berlaku 6 bulan (aturan Topik 5).
- `sisa > 0` → **penting**: batch yang sudah habis ditukar (FEFO) masih berstatus `AKTIF` dengan `sisa = 0`. Tanpa syarat ini liabilitas poin jadi terlalu besar (over-hitung).

### 6.2 Query Total (Versi Soal)

```sql
SELECT 
    COUNT(DISTINCT member_id)              AS total_member_berpoin,
    COALESCE(SUM(sisa), 0)                 AS total_poin_aktif,
    COALESCE(SUM(sisa) * 1000, 0)          AS total_nilai_rupiah
FROM poin_member
WHERE status = 'AKTIF' AND kadaluarsa_at > NOW() AND sisa > 0;
```

Konversi **1 poin = Rp1.000** (`nilaiPoinPerPoin = 1000`) konsisten dengan aturan penukaran di modul transaksi.

### 6.3 Rincian yang Ditampilkan

| Rincian | Isi |
| :--- | :--- |
| **Per member** | Nomor member, nama, tingkat (Silver/Gold), jumlah batch, total poin, nilai rupiah, tanggal kedaluwarsa terdekat (`MIN(kadaluarsa_at)`) |
| **Per cabang asal** | Nama cabang → total poin & nilai rupiah, JOIN `poin_member → transaksi → cabang` |

### 6.4 Kasus Khusus: Poin Warisan (Tanpa `transaksi_id`)

Batch `poin_member` yang dibuat tanpa `transaksi_id` (poin awal/seed/import) **tidak punya cabang asal** — tidak ada transaksi sumber untuk dicari.

Solusinya:

| Skenario | Perlakuan |
| :--- | :--- |
| Filter = **Semua Cabang** | **Tetap dihitung** pada KPI total, dan muncul sebagai baris `Tanpa Atribusi Cabang` pada tabel sebaran liabilitas — supaya total liabilitas kedai tidak hilang |
| Filter = **Cabang tertentu** | **Dikecualikan**, karena nilainya memang bukan dari cabang itu — tidak adil dialokasikan ke cabang mana pun |

Diimplementasikan via `UNION ALL`:

```sql
... GROUP BY c.id, c.nama
UNION ALL
SELECT x.nama, x.total_poin, x.total_nilai FROM (
    SELECT 'Tanpa Atribusi Cabang' AS nama,
           CAST(COALESCE(SUM(p.sisa), 0) AS SIGNED) AS total_poin,
           CAST(COALESCE(SUM(p.sisa) * ?, 0) AS SIGNED) AS total_nilai
    FROM poin_member p
    WHERE p.transaksi_id IS NULL
      AND p.status = 'AKTIF' AND p.kadaluarsa_at > NOW() AND p.sisa > 0
      AND ? = 0            -- hanya saat filter cabang kosong
      AND p.diperoleh_at >= ? AND p.diperoleh_at < ?
    GROUP BY (p.transaksi_id IS NULL)
) x
```

**Detail penting (sudah diuji):** tanpa `GROUP BY` di dalam subquery, `SELECT` agregat di MySQL **tetap menghasilkan satu baris** walau tidak ada baris yang cocok — sehingga baris "Tanpa Atribusi Cabang" tetap muncul dengan nilai Rp0 ketika filter cabang aktif. Membungkus cabang warisan dalam *derived table* dengan `GROUP BY` membuatnya benar-benar hilang saat filter cabang aktif, dan tetap tampil dengan nilai yang benar (963 poin / Rp963.000) saat filter "Semua Cabang".

---

## 7. Laporan 3 — Perkembangan Jumlah Member per Tingkat

### 7.1 Distribusi Silver vs Gold

```sql
SELECT tingkat, COUNT(*) FROM member WHERE aktif = 1 GROUP BY tingkat;
```

Besaran porsi (%) dihitung di Go. **Urutan bar ditampilkan konsisten**: `GOLD` → `SILVER` → lainnya, memakai helper `urutanTingkat()` + `sort.SliceStable`, bukan mengandalkan urutan acak dari `GROUP BY`.

### 7.2 Grafik Batang Pertumbuhan Member Baru 12 Bulan

Tantangan utama: **`GROUP BY bulan` hanya mengembalikan bulan yang punya data**, sehingga bulan sepi akan hilang dari grafik dan sumbu-x jadi tidak lengkap.

Solusi: **sumbu bulan dibangun di Go** (bukan dari SQL), lalu bulanan dicocokkan ke peta jumlah:

```go
bulan := make([]string, 0, 12)
for i := 11; i >= 0; i-- {
    bulan = append(bulan, geserBulan(akhir, -i))   // geserBulan: AddDate(0, n, 0)
}
```

Lalu SQL hanya mengambil data:

```sql
SELECT DATE_FORMAT(created_at, '%Y-%m') AS bulan, COUNT(*)
FROM member WHERE created_at >= ? AND created_at < ?
GROUP BY bulan;
```

Hasilnya digabung ke slice 12 bulan tadi:

```go
for _, b := range bulan {
    n := jumlah[b]          // 0 jika bulan ini tidak ada di peta
    kumulatif += n
    out = append(out, model.LaporanPertumbuhan{Bulan: b, JumlahBaru: n, TotalKumulatif: kumulatif, ...})
}
```

Dengan begitu bulan tanpa member baru **tetap tampil sebagai batang kosong** (tinggi 0%) — grafik jujur menunjukkan periode sepi, bukan menutupinya.

Helper terkait:

| Helper | Fungsi |
| :--- | :--- |
| `geserBulan(bulan, n)` | Geser format `YYYY-MM` sebanyak n bulan pakai `AddDate` (menangani panjang bulan dan tahun kabisatan dengan benar) |
| `labelBulan(bulan)` | `2026-11` → `Nov 2026` |
| `bulanServer(ctx)` | Method pada `AdminRepo` — ambil bulan berjalan dari `CURDATE()` server DB (bukan jam lokal aplikasi) |
| `batasBulan(dari, sampai)` | Ubah rentang bulan inklusif → rentang waktu inklusif-exclusive |
| `batasPeriode(periode)` | Ubah filter `YYYY-MM` → rentang waktu; periode kosong berarti tanpa batas |
| `urutanTingkat(tingkat)` | Bobot pengurutan tier: `GOLD` → `SILVER` → lainnya |

### 7.3 Tabel Rekap Pertubuhan

Kolom: `Bulan | Label Bulan | Member Baru | Total Kumulatif` — kumulatif dihitung saat iterasi slice 12 bulan, jadi selalu konsisten dengan grafik.

---

## 8. Filter, Ekspor CSV, dan Cetak

### 8.1 Filter

Dua filter, keduanya opsional dan dapat dikombinasikan:

| Parameter | Format | Perilaku |
| :--- | :--- | :--- |
| `?cabang=<id>` | angka | Diabaikan bila bukan angka positif → dianggap "Semua Cabang" |
| `?periode=YYYY-MM` | `2006-01` | Diabaikan bila gagal di-`time.Parse` → dianggap "Semua Periode" |

Validasi dilakukan di handler (`parseFilter`) dengan pola "invalid = jangan filter", sehingga input rusak tidak pernah membuat halaman error 500.

Rentang periode dibuat inklusif-exclusive agar batas antar bulan tidak tumpang tindih:

```go
mulai   = "2026-11-01 00:00:00"
selesai = "2026-12-01 00:00:00"   // t.AddDate(0, 1, 0)
```

Opsi dropdown periode diambil dari `SELECT DISTINCT DATE_FORMAT(created_at,'%Y-%m') FROM transaksi WHERE status='SELESAI'` — hanya bulan yang benar-benar ada transaksinya.

### 8.2 Ekspor CSV

```
GET /laporan/export.csv?jenis=promo|poin|member&cabang=&periode=
```

- `jenis` tervalidasi lewat `switch`; nilai tak dikenal di-*default* ke `promo` (tidak 500).
- Filter yang sama persis dipakai dengan halaman → **isi CSV dijamin identik dengan yang tampil di layar**.
- Nama file: `laporan-{jenis}-{YYYYMMDD}.csv`, dengan header `Content-Disposition: attachment`.
- **`Content-Type: text/csv; charset=utf-8`** dan **BOM UTF-8** (`0xEF 0xBB 0xBF`) ditulis di awal file.

**Kenapa BOM wajib?** Excel versi lama di Indonesia menganggap file CSV tanpa BOM sebagai ANSI/Windows-1252 sehingga karakter Indonesia jadi berantakan (huruf beraksen) dan rupiah/simbol jadi salah baca. BOM memaksa Excel mendeteksi UTF-8.

Struktur tiap CSV: judul laporan → tanggal ekspor → ringkasan angka → baris kosong → tabel rincian → baris TOTAL. Baris kosong *deliberate* dipakai sebagai pemisah visual di Excel.

### 8.3 Cetak

Tombol `window.print()` + aturan `@media print` pada `templates/laporan.html`:

```css
@media print {
    header, aside, footer, .no-print { display: none !important; }
    body { background: #fff; }
    main { margin-left: 0 !important; padding: 0 !important; max-width: none; }
    .panel, .stat-card, .table { box-shadow: none !important; break-inside: avoid; }
    .bar-track { border: 1px solid #ccc; }
}
```

Elemen `.no-print` (bar filter dan tombol ekspor/cetak) serta `header`, `aside`, `footer` disembunyikan; `margin-left` sidebar dikosongkan agar konten memenuhi lebar kertas; `break-inside: avoid` mencegah tabel terpotong antar halaman; grafik batang tetap dirender dengan garis pembatas agar tidak hilang saat dicetak hitam-putih.

---

## 9. Kontrol Akses (RBAC)

```go
adminOnly := authMw.RequireRole("ADMIN")
...
privat.Handle("GET /laporan",            adminOnly(http.HandlerFunc(laporan.Laporan)))
privat.Handle("GET /laporan/export.csv", adminOnly(http.HandlerFunc(laporan.ExportCSV)))
```

- Kedua route dilindungi middleware `RequireRole("ADMIN")` — pembatasan di sisi **server**, bukan sekadar menyembunyikan menu di UI.
- Peran **Kasir** dan **Member** yang membuka `/laporan` atau mencoba mengunduh CSV akan menerima **HTTP 403 Forbidden**.
- Route berada di grup `privat` (butuh login), jadi tamu juga tidak bisa mengakses halaman ini.

**Prinsip:** proteksi harus berlapis — UI disembunyikan (kemudahan) **DAN** server menolak (keamanan). Menyembunyikan menu saja bukan keamanan.

---

## 10. Ringkasan Keputusan Desain (Untuk Dijelaskan ke Dosen)

| Keputusan | Alasan |
| :--- | :--- |
| Tabel ledger `transaksi_promo` terpisah | Satu transaksi bisa memakai banyak promo dengan nominal berbeda; tabel child relasional menjaga normalisasi & memungkinkan `GROUP BY` per promo |
| Ledger ditulis di `TambahTransaksiKasir` saja | Jaminan data promo tidak pernah menyimpang dari transaksi (satu transaksi DB, bukan dua proses terpisah) |
| `status='SELESAI'` di dalam subquery | Jika di luar, diskon transaksi batal ikut ter-`SUM` |
| `LEFT JOIN` dari tabel `promo` | Promo yang belum dipakai tetap terlihat (evaluasi efektivitas promo) |
| Porsi %, kumulatif, urut tingkat dihitung di Go | Aturan tampilan lebih mudah dikontrol & diuji, dan sumbu bulan kosong butuh logika aplikasi |
| Filter tidak valid → diabaikan, bukan error | Prinsip robustness; user tidak boleh diblokir oleh satu parameter rusak |
| BOM UTF-8 pada CSV | Excel Indonesia membaca karakter dengan benar |
| `@media print` menyembunyikan chrome aplikasi | Hasil cetak bersih, fokus pada data |

---

## 11. Tanya Jawab yang Kemungkinan Ditanyakan Dosen

### 🔹 A. Tentang Sumber Data Laporan 1

**T1. "Kenapa tidak pakai `promo.terpakai * promo.nilai` saja? Bukankah lebih sederhana?"**
> Kolom `promo.nilai` adalah **parameter promo**, bukan rupiah yang diserap. Untuk `PERSENTASE_PRODUK` nilainya `10` yang berarti 10 persen — dikali jumlah pemakaian hasilnya Rp10, padahal diskon riilnya bisa Rp45.000 (10% dari harga Rp450.000). Untuk `BUY2_GET1`, nilainya `1` yang berarti "1 item gratis" — harus dikonversi ke harga item saat itu. Rumus naïve hanya benar untuk 2 dari 4 jenis promo. Karena itu dibuat ledger `transaksi_promo` yang menyimpan rupiah diskon aktual per pemakaian, berlaku universal untuk semua jenis promo.

**T2. "Kenapa perlu tabel ledger tersendiri, bukan simpan JSON di kolom `transaksi`?"**
> Tiga alasan. (1) **Normalisasi** — satu transaksi bisa memakai beberapa promo sekaligus (diskon produk + buy 2 gratis 1 + voucher), dan tiap promo punya nominal diskon berbeda; tiap baris ledger menyimpan relasi promo-nya. (2) **Agregasi** — SQL bisa langsung `GROUP BY promo_id` untuk laporan biaya; dengan JSON harus parsing di aplikasi. (3) **Konsistensi dengan pola tim** — sudah ada `transaksi_item` untuk detail item, ledger promo mengikuti pola yang sama, dan `LEFT JOIN` dari `promo` mudah dilakukan.

**T3. "Bagaimana menjamin angka di laporan tidak menyimpang dari transaksi?"**
> Penulisan ledger dikunci di alur penyimpanan transaksi dalam `internal/repository/transaksi.go`, dan selalu dilakukan di dalam `db.BeginTx` yang sama dengan `INSERT transaksi`, `transaksi_item`, dan `poin_member`. Semua `INSERT`/`UPDATE` memakai objek `tx`, sehingga bila salah satu gagal, seluruh perubahan di-*rollback* (`tx.Rollback()`) termasuk ledger. Tidak ada endpoint atau query lain yang menulis ke `transaksi_promo`. Ditambah dua pengaman di level DDL: `UNIQUE KEY (transaksi_id, promo_id)` mencegah satu promo tercatat dua kali pada transaksi yang sama, dan `ON DELETE CASCADE` dari `transaksi` memastikan ledger ikut terhapus bila transaksi dihapus — sehingga mustahil ada ledger tanpa transaksi induknya.

**T4. "Kenapa transaksi DIBATALKAN tidak dihitung? Mengapa tidak pakai filter di luar JOIN?"**
> Justru itu yang perlu dijelaskan: filter `status = 'SELESAI'` **wajib** diletakkan di dalam subquery. Kalau ditaruh di `WHERE` luar, baris ledger milik transaksi yang dibatalkan tetap lolos `LEFT JOIN` ke tabel `promo`, sehingga `SUM(diskon)` di dalam subquery ikut menjumlahkan diskon yang sudah dibatalkan — hasilnya jadi over-hitung (lebih besar dari kenyataan). Menaruh filter di dalam subquery memastikan agregasi hanya menghitung baris yang benar-benar valid.

**T5. "Bagaimana pembatalan transaksi memengaruhi laporan?"**
> `BatalkanTransaksi` mengubah status transaksi menjadi `DIBATALKAN`, jadi baris ledger-nya otomatis tidak terhitung di Laporan 1 karena query memfilter `t.status = 'SELESAI'`. Selain itu counter `promo.terpakai` dan `voucher.terpakai` dikembalikan (`GREATEST(terpakai - 1, 0)`), dan poin yang diperoleh dari transaksi itu di-*void* (`status='DIBATALKAN', sisa=0`) sehingga juga hilang dari Laporan 2.

**T6. "Kenapa promo yang belum pernah dipakai tetap ditampilkan?"**
> Karena tujuan laporan ini adalah **menilai efektivitas promo**. Kalau promo dengan biaya Rp0 disembunyikan, pemilik tidak bisa melihat promo mana yang tidak pernah dipakai dan mungkin perlu ditinjau. Karena itu query pakai `LEFT JOIN` dari `promo` ke subquery ledger, dengan `COALESCE(..., 0)` untuk jumlah pemakaian dan total biaya.

### 🔹 B. Tentang Laporan 2 (Poin)

**T7. "Kenapa syarat `sisa > 0` itu penting?"**
> Karena batch poin yang **sudah habis ditukar** (konsumsi FEFO) tetap berstatus `AKTIF` dengan `sisa = 0`. Kalau hanya dicek `status='AKTIF'` dan belum kedaluwarsa, poin yang sudah dibayar ke member ikut terhitung — liabilitas poin jadi over-hitung. Syarat `sisa > 0` memastikan hanya saldo yang benar-benar masih menjadi kewajiban kedai yang dihitung.

**T8. "Bagaimana cara menghitung nilai rupiah poin?"**
> `SUM(sisa) * 1000`, sesuai aturan penukaran 1 poin = Rp1.000. Konstantanya ada di dua tempat yang saling dijaga: `nilaiPoinPerPoin = 1000` di `internal/repository/laporan.go` (dipakai modul laporan) dan `kalkulasi.NilaiPoin = 1000` di `internal/kalkulasi/transaksi.go` (dipakai mesin kalkulasi transaksi). Keduanya bernilai sama dan sama-sama dipakai untuk menghitung `total_bayar` saat penukaran poin, sehingga tidak ada risiko angka konversi berbeda antar modul.

**T9. "Kenapa poin warisan (tanpa `transaksi_id`) tidak bisa diatribusikan ke cabang?"**
> Karena batch itu dibuat tanpa transaksi sumber — tidak ada `transaksi.cabang_id` yang bisa dicari. Secara fisik mustahil diketahui cabang asalnya. Kalau dipaksa masuk ke cabang mana pun, itu data palsu. Solusinya: (1) saat filter "Semua Cabang", poin warisan **tetap dihitung** di KPI total dan tampil sebagai baris `Tanpa Atribusi Cabang` — supaya liabilitas total kedai tidak hilang; (2) saat filter cabang tertentu, poin warisan **dikecualikan**, karena nilainya memang bukan kewajiban cabang tersebut. Diimplementasikan dengan `UNION ALL` dan syarat `? = 0` pada cabang warisan. Ada satu jebakan SQL yang perlu diperhatikan: `SELECT` agregat tanpa `GROUP BY` selalu menghasilkan satu baris even when tidak ada baris yang cocok, sehingga baris "Tanpa Atribusi Cabang" sempat tetap muncul dengan nilai Rp0 saat filter cabang aktif. Solusinya membungkus cabang warisan dalam *derived table* dengan `GROUP BY` — hal ini sudah saya temukan lewat pengujian dan sudah diperbaiki.

**T10. "Apa itu 'kedaluwarsa terdekat' dan mengapa penting ditampilkan?"**
> Itu `MIN(kadaluarsa_at)` dari seluruh batch aktif milik member tersebut — tanggal saat saldo poin member itu paling cepat habis/tidak berlaku. Ini penting untuk manajemen: member dengan tanggal kedaluwarsa dekat adalah kandidat terbaik untuk program retensi, dan pemilik bisa memprioritaskannya sebelum poin hangus.

**T11. "Kenapa poin yang sudah kedaluwarsa tidak ditampilkan sebagai riwayat?"**
> Karena modul ini adalah **laporan liabilitas aktif** — posisinya untuk menunjukkan berapa dana yang harus disiapkan. Poin kedaluwarsa sudah menjadi kerugian yang tidak berutang lagi ke member. Untuk audit riwayat kedaluwarsa, ada modul Lingkup 5 (Dinda) yang menangani monitoring masa berlaku.

### 🔹 C. Tentang Laporan 3 (Member)

**T12. "Kenapa grafik batang butuh sumbu bulan yang dibangun di Go? Bukankah SQL saja cukup?"**
> Karena `GROUP BY bulan` di SQL **hanya mengembalikan bulan yang punya data**. Kalau ada 12 bulan dan member baru hanya muncul di 4 bulan, SQL hanya mengembalikan 4 baris — 8 bulan sepi hilang dari grafik, sumbu-x jadi tidak lengkap dan grafik menyesatkan (seolah-olah tidak ada periode sepi). Solusinya: Go membangun daftar 12 bulan dulu (dengan `geserBulan`), SQL hanya mengambil data, lalu keduanya dicocokkan. Bulan tanpa data diisi `n := jumlah[b]` yang bernilai 0, sehingga tetap tampil sebagai batang kosong — jujur menunjukkan periode sepi.

**T13. "Kenapa pakai `AddDate` untuk geser bulan, bukan Addition string manual?"**
> `time.Parse("2006-01", ...)` lalu `AddDate(0, n, 0)` memakai kalender sungguhan, sehingga aman untuk panjang bulan yang berbeda (Februari 28/29 hari) dan pergantian tahun. Penambahan manual pada string seperti "2026-12" + 1 akan menghasilkan "2026-13" yang salah. Detail kecil ini sering jadi bahan pertanyaan.

**T14. "Kenapa urutan Silver/Gold ditentukan di Go, bukan di SQL `ORDER BY`?"**
> Karena `GROUP BY tingkat` pada MySQL tidak menjamin urutan hasil (bisa urut acak atau sesuai urutan internal). Menentukan urut GOLD → SILVER di Go dengan `sort.SliceStable` + helper `urutanTingkat()` membuat tampilan konsisten dan deterministik di setiap render, yang penting untuk laporan yang dicetak dan dibandingkan antar periode.

**T15. "Kenapa `WHERE aktif = 1` pada distribusi member?"**
> Karena member yang sudah non-aktif (soft delete) tidak lagi dihitung sebagai pelanggan aktif. Menghitungnya membuat demografi member dan KPI "Total Member" terlihat lebih besar dari kenyataan — dan berisiko menyesatkan untuk keputusan bisnis.

### 🔹 D. Tentang Filter, CSV, dan Cetak

**T16. "Kenapa periode yang tidak valid diabaikan, bukan ditolak dengan error?"**
> Prinsip robustness: satu parameter rusak tidak boleh membuat seluruh halaman tidak bisa diakses. Filter tidak valid diperlakukan sebagai "tidak memfilter" (semua periode), sesuai dokumentasi. Ini juga alasan validasi dilakukan di `parseFilter` dengan `strconv.Atoi` dan `time.Parse` yang mengembalikan error → default.

**T17. "Kenapa pakai rentang inklusif-exclusive (>= awal AND < akhir)?"**
> Untuk batas antar bulan agar tidak ada baris yang terhitung dua kali. Kalau pakai `<= akhir`, transaksi tepat pada tanggal 1 pukul 00:00:00 bulan berikutnya akan masuk ke bulan sebelumnya DAN bulan berikutnya, sehingga total kumulatif jadi dobel. Dengan batas `<= 31 Desember 23:59:59` per bulan, datetime dengan presisi mikrosecond bisa terlewat. `AddDate(0,1,0)` aman untuk semua bulan.

**T18. "Kenapa CSV diberi BOM UTF-8?"**
> Excel di Indonesia (terutama versi lama) tanpa BOM menganggap file CSV sebagai ANSI/Windows-1252. Akibatnya karakter Indonesia berubah (mis. huruf beraksen), dan simbol rupiah/simbol lain salah baca. BOM UTF-8 (`0xEF 0xBB 0xBF`) memaksa Excel membuka file sebagai UTF-8. File CSV polos (tanpa BOM) akan rusak di Excel.

**T19. "Bagaimana menjamin isi CSV sama dengan yang tampil di layar?"**
> Keduanya memanggil fungsi yang sama, `LaporanAnalitik(ctx, parseFilter(r))`, dengan filter dari query string yang sama persis. Tidak ada perhitungan duplikat. Perbedaannya hanya di tahap penyajian: HTML memformat ke tabel, CSV memakai `encoding/csv` (yang otomatis meng-*quote* field yang mengandung koma atau newline, sehingga aman dari CSV injection akibat nama promo/member).

**T20. "Kenapa `jenis` CSV divalidasi dengan switch, bukan langsung dipakai?"**
> Untuk mencegah parameter tak dikenal (atau percobaan manipulasi) menyebabkan error 500. `switch` dengan `default` mengembalikan `promo`, sehingga request selalu dilayani valid. Ini pola validasi *whitelist* — selalu diasumsikan nilai yang tidak dikenal tidak dipercaya.

**T21. "Kenapa `Content-Type` dan `Content-Disposition` itu penting?"**
> `Content-Type: text/csv; charset=utf-8` memberi tahu browser format datanya, sehingga bisa langsung diunduh/dibuka sebagai CSV, bukan disimpan sebagai HTML. `Content-Disposition: attachment; filename="..."` memaksa browser mengunduh file dengan nama yang benar, bukan menampilkannya di tab.

**T22. "Bagaimana tombol cetak bekerja?"**
> `window.print()` memanggil dialog cetak browser. Yang membuat hasilnya rapi adalah CSS `@media print` di `templates/laporan.html`: elemen `.no-print` (sidebar, topbar, bar filter, tombol ekspor/cetak) disembunyikan, sementara grafik batang diberi `border` agar tetap terbaca saat dicetak hitam-putih. Semua diatur lewat aturan `@media print` di CSS, jadi tidak ada logika JS tambahan.

### 🔹 E. Tentang Arsitektur dan Kualitas Kode

**T23. "Mengapa handler dan repository dipisah?"**
> Arsitektur *layered* yang dipakai proyek: `handler` (HTTP, parsing, presentasi), `repository` (SQL & agregasi), `model` (DTO), plus package `internal/kalkulasi` untuk logika bisnis murni tanpa query. Handler tidak pernah menulis SQL; repository tidak tahu soal HTTP. Pola yang sama dipakai Nabila (Lingkup 1/2 + Auth) dan Rahma (Lingkup 3), sehingga mudah dipelajari dan konsisten di seluruh proyek.

**T24. "Kenapa `LaporanAnalitik` menggabungkan beberapa query dalam satu fungsi?"**
> Karena ketiga laporan dimuat dalam satu request halaman dan saling melengkapi sebagai satu ringkasan analitik. Menggabungkannya ke satu fungsi repository membuat layer HTTP tetap tipis, dan bila ada error di salah satu bagian, pesannya dibungkus dengan konteks (`fmt.Errorf("laporan biaya promo: %w", err)`) sehingga mudah dilacak. Trade-off: bila nanti butuh caching per laporan, pemisahannya bisa dilakukan tanpa mengubah kontrak handler.

**T25. "Kenapa pakai `CAST(... AS SIGNED)` di query?"**
> Karena `SUM()` pada kolom `INT` di MySQL mengembalikan `DECIMAL`. Scan ke variabel `int` di Go akan gagal dengan error konversi tipe. `CAST(... AS SIGNED)` mengubah hasilnya jadi integer agar aman dipindai ke `int`. Ini detail teknis kecil tapi penting — kalau lupa, laporan akan error saat runtime.

**T26. "Bagaimana kalau database sedang tidak tersedia?"**
> Query mengembalikan error yang di-*wrap* dengan konteks di setiap lapisan repository, lalu handler meneruskannya ke helper `gagal(w, err)` yang sudah ada di `internal/handler/errors.go` (menghasilkan respons error yang rapi, bukan panic). Tidak ada panic yang tidak tertangani.

**T27. "Kenapa `PeriodeTersedia` diambil dari tabel `transaksi`, bukan dari `member` atau `poin_member`?"**
> Karena filter periode dipakai bersamaan untuk ketiga laporan, dan tabel `transaksi` adalah sumber data paling universal yang ada di semua skenario. Bulannya juga otomatis menampilkan periode yang memang ada aktivitasnya, bukan bulan kosong yang tidak pernah terjadi.

**T28. "Apa yang terjadi kalau dua admin membuka halaman laporan bersamaan?"**
> Tidak ada transaksi *write* sama sekali pada halaman laporan — seluruh operasi hanya `SELECT`. Jadi tidak ada risiko *lock* atau *race condition*. Halaman analitik yang sering diakses paling aman memakai transaksi *read-only*.

**T29. "Bagaimana testing dilakukan?"**
> Modul diuji secara manual dengan skenario: (1) transaksi dengan promo persentase, B2G1, voucher, dan min. belanja; (2) pembatalan transaksi untuk memastikan biaya promo & poin hilang dari laporan; (3) filter per cabang dan per periode, termasuk kombinasi keduanya; (4) filter dengan nilai tidak valid; (5) ekspor CSV ketiga jenis laporan; (6) login sebagai Kasir dan Member untuk memastikan 403 Forbidden; (7) cetak ke PDF untuk memeriksa tampilan.
>
> Pengujian dilakukan langsung terhadap database `seduhpoin` berisi transaksi simulasi, dengan memverifikasi angka yang tampil di halaman dan isi file CSV. Pengujian juga dilakukan dengan `go build ./...`, `go vet ./...`, dan `go test ./...` (termasuk unit test logika kalkulasi milik Lingkup 3) — semuanya lolos. Pengujian menemukan satu bug pada modul ini: baris "Tanpa Atribusi Cabang" tetap muncul bernilai Rp0 saat filter cabang aktif, yang sudah diperbaiki (lihat T9).

**T30. "Apa Tantangan terbesar dan bagaimana diselesaikan?"**
> Tantangan utamanya adalah **akurasi laporan biaya promo**. Sumber naif `promo.terpakai * promo.nilai` menghasilkan angka yang keliru untuk promo persentase dan B2G1, dan tidak bisa membedakan transaksi batal. Solusinya membangun ledger `transaksi_promo` yang mencatat rupiah diskon aktual, ditulis secara atomik bersama transaksi, lalu mengagregasi dengan filter di dalam subquery agar transaksi batal tidak ikut terhitung. Tantangan kedua adalah grafik pertumbuhan member yang bulan kosongnya hilang — diselesaikan dengan membangun sumbu bulan di Go.

**T31. "Kenapa modul laporan tidak ikut menghitung diskon promo sendiri?"**
> Karena pemisahan tanggung jawab antar lingkup. Perhitungan diskon (termasuk aturan bentrok voucher dan promo kombinasi) adalah milik Lingkup 3 di package `internal/kalkulasi`, yang sudah punya unit test sendiri. Modul Lingkup 6 **konsumen** dari hasil kalkulasi itu: mencatat nominal diskon ke ledger lalu mengagregasinya menjadi laporan. Keuntungannya: tidak ada duplikasi aturan bisnis di dua tempat, dan angka laporan dijamin identik dengan yang terpotong di struk kasir.

**T32. "Kenapa `batal.go` tidak ikut menghapus baris ledger?"**
> Karena pembatalan bukan penghapusan data, melainkan perubahan status transaksi menjadi `DIBATALKAN`. Baris ledger sengaja dibiarkan agar jejak historis promo tetap ada untuk audit. Laporan tidak menghitungnya karena query memfilter `t.status = 'SELESAI'`. Jadi pembatalan tercermin secara logika (tidak dihitung), bukan secara fisik (tidak dihapus).

---

## 12. Cara Menjalankan & Verifikasi Cepat

```bash
# 1. Siapkan database (XAMPP aktif, import db/schema.sql)
#    atau jalankan db/migrate_laporan.sql untuk instalasi lama

# 2. Jalankan aplikasi
go run ./cmd/web

# 3. Login Admin
#    Email    : admin@seduhkopi.com
#    Password : admin123

# 4. Buka http://localhost:8080/laporan

# 5. Uji pembatasan akses — login sebagai Kasir/Member, buka /laporan
#    Harusnya: 403 Forbidden
```

### Kredensial Akun Demo

| Peran | Email | Password | Halaman Utamah |
| :--- | :--- | :--- | :--- |
| Admin / Pemilik | `admin@seduhkopi.com` | `admin123` | `/laporan` (modul ini) |
| Kasir | `kasir@seduhkopi.com` | `kasir123` | `/kasir/transaksi` |
| Member | `member@seduhkopi.com` | `member123` | `/member/poin` |

> Password disimpan sebagai **hash bcrypt** (`$2a$10$...`), bukan teks polos — jadi memang tidak bisa dibaca langsung dari tabel `users`. Ini yang bisa ditunjukkan sebagai bukti keamanan.

### Hasil Verifikasi (data demo saat ini)

Pengujian dilakukan terhadap database `seduhpoin` berisi transaksi simulasi. Angka berikut **bukan contoh karangan** — semuanya hasil eksekusi nyata:

| Yang Diuji | Hasil |
| :--- | :--- |
| Total biaya promo | **Rp143.200** dari **11 kali** pemakaian, tersebar di 5 promo |
| Poin aktif | **1.058 poin** = **Rp1.058.000** liabilitas |
| Sebaran liabilitas | Pusat 40, Timur 27, Barat 28, warisan (tanpa atribusi) 963 poin |
| Filter cabang = Pusat | Biaya promo turun jadi 4 kali / **Rp43.000**; poin jadi 40 poin / Rp40.000 |
| Filter periode tidak valid (`2026-13`) | Diabaikan → tetap menampilkan semua periode, HTTP 200 |
| Baris "Tanpa Atribusi Cabang" | Tampil (963 poin) saat semua cabang; **hilang** saat filter cabang aktif |
| Ekspor CSV 3 jenis | Berhasil, header `text/csv; charset=utf-8` + BOM UTF-8 |
| Akses Kasir & Member | **403 Forbidden** di `/laporan` maupun `/laporan/export.csv` |
| `go build` / `go vet` / `go test` | Semua lolos |

### Checklist Demonstrasi ke Dosen

- [ ] Buka `/laporan` sebagai Admin → 4 KPI tampil (Total Biaya Promo, Poin Aktif, Nilai Rupiah Poin, Total Member).
- [ ] Tunjukkan filter cabang (Pusat/Timur/Barat) → angka berubah sesuai cabang.
- [ ] Tunjukkan filter periode (YYYY-MM) + kombinasi dengan cabang.
- [ ] Uji periode tidak valid (mis. `2026-13`) → sistem mengabaikannya, tidak error.
- [ ] Jelaskan alasan `transaksi_promo` dipakai, bukan `terpakai * nilai`, sambil membuka `internal/repository/transaksi.go`.
- [ ] Ekspor CSV untuk ketiga jenis laporan → buka di Excel, pastikan karakter Indonesia terbaca benar.
- [ ] Klik cetak → preview PDF bersih tanpa sidebar.
- [ ] Login sebagai Kasir → buka `/laporan` → **403 Forbidden**.
- [ ] Tunjukkan baris `Tanpa Atribusi Cabang` pada tabel sebaran liabilitas poin (mode Semua Cabang).
- [ ] Tunjukkan tabel `transaksi_promo` di phpMyAdmin sebagai bukti ledger.

---

## 13. Kesimpulan

Lingkup 6 menghasilkan modul pelaporan analitik yang memenuhi tiga laporan wajib Topik 5, plus filter, grafik, ekspor CSV, dan cetak. Keputusan desain terbesarnya adalah **membangun ledger `transaksi_promo`** — tabel child yang mencatat rupiah diskon aktual setiap pemakaian promo secara atomik bersama transaksi — sehingga laporan biaya promo menjadi akurat untuk keempat jenis promo, dan otomatis konsisten dengan pembatalan transaksi.

Modul ini juga **konsisten dengan modul-modul lain** di proyek:

| Dengan modul | Hubungannya |
| :--- | :--- |
| **Lingkup 3 (Rahma)** — `internal/kalkulasi` | Modul ini memakai output kalkulasi diskon, tidak menghitung ulang |
| **Lingkup 4 (Hilal)** — `internal/repository/batal.go` | Status `DIBATALKAN` otomatis mengeluarkan transaksi dari hitungan laporan |
| **Lingkup 5 (Dinda)** — `internal/repository/member_tier.go` | Distribusi Silver/Gold di laporan memakai `member.tingkat` yang dipakai juga oleh evaluasi tier |

**Poin yang paling kuat untuk dipresentasikan:** laporan ini bukan sekadar "menampilkan angka", tapi **menjamin angka itu benar** — mulai dari sumbernya (ledger rupiah aktual, bukan estimasi), kelulusannya (satu transaksi DB), hingga sinkronnya dengan pembatalan (filter status), dengan pengaman lapis di level DDL. Dan semua klaim angka di dokumen ini bisa dibuktikan langsung di phpMyAdmin dan di browser saat presentasi.

---

*Dokumen ini disusun oleh LUHUR untuk keperluan presentasi tugas kelompok — Sistem Informasi Manajemen: Kedai Kopi Seduh (SeduhPoin).*
