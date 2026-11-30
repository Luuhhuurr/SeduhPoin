-- SeduhPoin — migrasi perbaikan Lingkup 6
-- Jalankan pada database yang SUDAH ada (jangan DROP DATABASE).
-- Idempoten: aman dijalankan berulang kali.

-- 1. Ledger alokasi poin: batch poin mana yang dipakai sebuah transaksi.
--    Dipakai untuk memulihkan saldo pada batch asalnya saat transaksi dibatalkan.
CREATE TABLE IF NOT EXISTS transaksi_poin (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    transaksi_id BIGINT UNSIGNED NOT NULL,
    poin_id BIGINT UNSIGNED NOT NULL,
    jumlah INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_transaksi_poin (transaksi_id, poin_id),
    KEY idx_trxpoin_poin (poin_id),
    CONSTRAINT fk_trxpoin_transaksi FOREIGN KEY (transaksi_id) REFERENCES transaksi(id) ON DELETE CASCADE,
    CONSTRAINT fk_trxpoin_poin FOREIGN KEY (poin_id) REFERENCES poin_member(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2. Email member harus unik agar binding akun login ke kartu member tidak ambigu.
--    (MySQL mengizinkan banyak NULL pada UNIQUE index.)
SET @idx_email := (SELECT COUNT(*) FROM information_schema.STATISTICS
                   WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'member'
                     AND INDEX_NAME = 'uk_member_email');
SET @sql := IF(@idx_email = 0,
    'ALTER TABLE member ADD UNIQUE KEY uk_member_email (email)',
    'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 3. Akun demo member harus terikat ke kartu member agar halaman loyalitas
--    menampilkan data yang benar (bukan data member lain).
--    Dijaga agar tidak menabrak email member lain yang sudah memakai alamat itu.
UPDATE member
SET email = 'member@seduhkopi.com'
WHERE nomor_member = 'MBR-002'
  AND NOT EXISTS (
      SELECT 1 FROM (SELECT email FROM member WHERE email = 'member@seduhkopi.com') x
  );

-- 4. Kasir dapat ditugaskan ke satu cabang (users.cabang_id).
--    NULL berarti kasir boleh bertransaksi di semua cabang.
SET @col_cabang := (SELECT COUNT(*) FROM information_schema.COLUMNS
                    WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users'
                      AND COLUMN_NAME = 'cabang_id');
SET @sql := IF(@col_cabang = 0,
    'ALTER TABLE users ADD COLUMN cabang_id BIGINT UNSIGNED NULL AFTER role',
    'DO 0');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
