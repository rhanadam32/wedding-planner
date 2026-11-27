-- ========================================================
-- Seed Data Wedding Planner
-- Diimpor langsung sesuai data di gsheet/database.ods
-- ========================================================

-- 1. Insert Data Users (Password menggunakan Hash MD5)
-- Akun bawaan:
-- - username: 'admin' | plain: 'admin123' -> MD5: '0192023a7bbd73250516f069df18b500'
-- - username: 'user'  | plain: 'user123'  -> MD5: '6ad14ba9986e3615423dfca256d04e3f'
INSERT INTO users (id_user, username, password, name, role)
VALUES
    (1, 'admin', '0192023a7bbd73250516f069df18b500', 'Ummi Hasanah', 'admin'),
    (2, 'user', '6ad14ba9986e3615423dfca256d04e3f', 'Raihan', 'admin')
ON CONFLICT (id_user) DO UPDATE 
SET username = EXCLUDED.username,
    password = EXCLUDED.password,
    name = EXCLUDED.name,
    role = EXCLUDED.role;

-- Sinkronkan sequence users
SELECT setval('users_id_user_seq', (SELECT MAX(id_user) FROM users));

-- 2. Insert Data Pengantin
INSERT INTO pengantin (id, id_user, calon_pengantin_pria, calon_pengantin_wanita, tanggal_pernikahan, lokasi)
VALUES
    (1, 1, 'Raihan', 'Ummi Hasanah', '2027-01-17', 'Kota Probolinggo')
ON CONFLICT (id_user) DO UPDATE
SET calon_pengantin_pria = EXCLUDED.calon_pengantin_pria,
    calon_pengantin_wanita = EXCLUDED.calon_pengantin_wanita,
    tanggal_pernikahan = EXCLUDED.tanggal_pernikahan,
    lokasi = EXCLUDED.lokasi;

SELECT setval('pengantin_id_seq', (SELECT COALESCE(MAX(id), 1) FROM pengantin));

-- 3. Insert Data Tamu
INSERT INTO tamu (id, id_user, nama_tamu, kategori, kontak, konfirmasi)
VALUES
    (1, 1, 'oda nobunaga1', 'temen seperjuangan', '82222', 'Pending'),
    (1788957924979, 2, 'bapak sudi', '-', '', 'Pending')
ON CONFLICT (id) DO NOTHING;

-- 4. Insert Data Transaksi
INSERT INTO transaksi (id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit)
VALUES
    (1, 1, '2026-09-01', 'Tabungan Bulanan', 'Tabungan', 2000000),
    (2, 2, '2026-09-02', 'beli cincin', 'Mahar', -550000),
    (1788957747971, 1, '2026-09-09', 'tabung bulanan', 'tabungan', 500000),
    (1788957797405, 2, '2026-09-09', 'beli cilok', 'konsumsi', -20000),
    (1788958158475, 1, '2026-09-16', 'Tis', '', -50000)
ON CONFLICT (id_transaksi) DO NOTHING;

-- 5. Insert Data Rencana
INSERT INTO rencana (id, id_user, tugas_rencana, tgl_deadline, status)
VALUES
    (1, 1, 'Menentukan tanggal & konsep pernikahan', 'May 2027', 'selesai'),
    (2, 1, 'Mengurus Dokumen di KUA', 'April 2027', 'selesai'),
    (3, 1, 'Beli Cincin Nikah', 'December 2026', 'selesai'),
    (1788957685247, 2, 'booking catering', '2027-01-02', 'selesai'),
    (1788958127594, 2, 'Test', '2026-09-18', 'selesai')
ON CONFLICT (id) DO NOTHING;
