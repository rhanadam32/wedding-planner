-- ========================================================
-- Schema Database Wedding Planner (Supabase PostgreSQL)
-- Dibuat sesuai dengan struktur spreadsheet gsheet/database.ods
-- ========================================================

-- Aktifkan ekstensi uuid jika dibutuhkan di masa mendatang
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. TABEL USERS (Sesuai Sheet Users)
-- Kolom: id_user, username, password, name, role
-- Catatan Keamanan: Kolom password menyimpan hash MD5 (32 karakter heksadesimal)
CREATE TABLE IF NOT EXISTS users (
    id_user BIGSERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(32) NOT NULL, -- Menyimpan hash MD5 (32 karakter hex)
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'admin',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 2. TABEL PENGANTIN / PROFIL PERNIKAHAN (Sesuai Sheet Pengantin)
-- Kolom: id, id_user, calon_pengantin_pria, calon_pengantin_wanita, tanggal_pernikahan, Lokasi
CREATE TABLE IF NOT EXISTS pengantin (
    id BIGSERIAL PRIMARY KEY,
    id_user BIGINT UNIQUE REFERENCES users(id_user) ON DELETE CASCADE,
    calon_pengantin_pria VARCHAR(255) DEFAULT '',
    calon_pengantin_wanita VARCHAR(255) DEFAULT '',
    tanggal_pernikahan VARCHAR(100) DEFAULT '',
    lokasi TEXT DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 3. TABEL TAMU (Sesuai Sheet Tamu)
-- Kolom: id, nama_tamu, kategori, kontak, konfirmasi, id_user
CREATE TABLE IF NOT EXISTS tamu (
    id BIGINT PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    nama_tamu VARCHAR(255) NOT NULL,
    kategori VARCHAR(100) DEFAULT '',
    kontak VARCHAR(100) DEFAULT '',
    konfirmasi VARCHAR(50) DEFAULT 'Pending',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 4. TABEL TRANSAKSI (Sesuai Sheet Transaksi)
-- Kolom: id_transaksi, tanggal, Keterangan, Kategori, Kredit_Debit, id_user
CREATE TABLE IF NOT EXISTS transaksi (
    id_transaksi BIGINT PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    tanggal VARCHAR(50) NOT NULL,
    keterangan TEXT NOT NULL,
    kategori VARCHAR(100) DEFAULT '',
    kredit_debit NUMERIC(15, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 5. TABEL RENCANA (Sesuai Sheet Rencana)
-- Kolom: id, TugasRencana, tgl_deadline, status, id_user
CREATE TABLE IF NOT EXISTS rencana (
    id BIGINT PRIMARY KEY,
    id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
    tugas_rencana TEXT NOT NULL,
    tgl_deadline VARCHAR(50) DEFAULT '',
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- 6. TABEL TARGET TABUNGAN (Goal tabungan per user)
CREATE TABLE IF NOT EXISTS tabungan_goal (
    id_user BIGINT PRIMARY KEY REFERENCES users(id_user) ON DELETE CASCADE,
    target_tabungan NUMERIC(15, 2) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Index untuk performa query berdasarkan id_user
CREATE INDEX IF NOT EXISTS idx_pengantin_user ON pengantin(id_user);
CREATE INDEX IF NOT EXISTS idx_tamu_user ON tamu(id_user);
CREATE INDEX IF NOT EXISTS idx_transaksi_user ON transaksi(id_user);
CREATE INDEX IF NOT EXISTS idx_rencana_user ON rencana(id_user);
