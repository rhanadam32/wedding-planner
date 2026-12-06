# 💍 Wedding Planner - Golang Backend & Supabase PostgreSQL

Backend untuk Wedding Planner Web App yang dibangun dengan **Golang** dan terhubung ke database **Supabase PostgreSQL**. Struktur database dan data awal (seed) telah disesuaikan 100% dengan spreadsheet `gsheet/database.ods`.

---

## 🗄️ 1. Struktur Database Supabase (PostgreSQL)

Database terdiri dari 5 tabel utama:

1. **`users`** (Akun Login & Pengguna)
   - `id_user` (BIGSERIAL / Primary Key)
   - `username` (VARCHAR, Unique)
   - `password` (VARCHAR)
   - `name` (VARCHAR)
   - `role` (VARCHAR)

2. **`pengantin`** (Profil Pernikahan & Hari-H)
   - `id` (BIGSERIAL / Primary Key)
   - `id_user` (BIGINT, Foreign Key ke `users.id_user`)
   - `calon_pengantin_pria` (VARCHAR)
   - `calon_pengantin_wanita` (VARCHAR)
   - `tanggal_pernikahan` (VARCHAR / YYYY-MM-DD)
   - `lokasi` (TEXT)

3. **`tamu`** (Daftar Tamu Undangan & RSVP)
   - `id` (BIGINT / Primary Key)
   - `id_user` (BIGINT, Foreign Key ke `users.id_user`)
   - `nama_tamu` (VARCHAR)
   - `kategori` (VARCHAR)
   - `kontak` (VARCHAR)
   - `konfirmasi` (VARCHAR: `Pending` | `Hadir` | `Tidak Hadir`)

4. **`transaksi`** (Manajemen Anggaran & Arus Kas)
   - `id_transaksi` (BIGINT / Primary Key)
   - `id_user` (BIGINT, Foreign Key ke `users.id_user`)
   - `tanggal` (VARCHAR / YYYY-MM-DD)
   - `keterangan` (TEXT)
   - `kategori` (VARCHAR)
   - `kredit_debit` (NUMERIC: Positif = Debit/Pemasukan, Negatif = Kredit/Pengeluaran)

5. **`rencana`** (Checklist & Timeline Tugas)
   - `id` (BIGINT / Primary Key)
   - `id_user` (BIGINT, Foreign Key ke `users.id_user`)
   - `tugas_rencana` (TEXT)
   - `tgl_deadline` (VARCHAR)
   - `status` (VARCHAR: `pending` | `selesai`)

---

## 🚀 2. Panduan Setup Supabase

### Langkah A: Buat Project di Supabase
1. Buka [https://supabase.com](https://supabase.com) dan login/daftar.
2. Buat project baru (misal: `wedding-planner`).
3. Simpan **Database Password** yang Anda buat.

### Langkah B: Jalankan SQL Schema & Seed Data
1. Di Dashboard Supabase, buka menu **SQL Editor** di sisi kiri.
2. Klik **New query**.
3. Buka file `database/schema.sql`, salin seluruh isinya, tempel ke SQL Editor Supabase, lalu klik **Run**.
4. Buka file `database/seed.sql`, salin isinya, tempel ke SQL Editor Supabase, lalu klik **Run** untuk memasukkan data awal dari `gsheet/database.ods`.

### Langkah C: Ambil Connection String (URI)
1. Buka menu **Project Settings** (ikon gerigi) -> **Database**.
2. Scroll ke bagian **Connection string**.
3. Pilih tab **URI**.
   - **Transaction Pooler (Port 6543 - Sangat Direkomendasikan)**:
     `postgresql://postgres.[PROJECT-REF]:[PASSWORD]@aws-0-[REGION].pooler.supabase.com:6543/postgres?sslmode=require`
   - Atau **Direct Connection (Port 5432)**:
     `postgresql://postgres:[PASSWORD]@db.[PROJECT-REF].supabase.co:5432/postgres?sslmode=require`
4. Ganti `[PASSWORD]` dengan password database Anda.

---

## ⚙️ 3. Konfigurasi Backend Golang

1. Buka file `backend/.env` (atau salin dari `backend/.env.example`).
2. Masukkan connection string Supabase Anda ke `DATABASE_URL`:
   ```env
   PORT=8080
   DATABASE_URL=postgresql://postgres.xxxxx:passwordmu@aws-0-ap-southeast-1.pooler.supabase.com:6543/postgres?sslmode=require
   AUTO_MIGRATE=true
   ```

---

## ▶️ 4. Menjalankan Backend Golang

Pastikan Anda berada di direktori `backend`:

```bash
cd backend
go run main.go
```

Output jika berhasil:
```
✅ Successfully connected to Supabase PostgreSQL!
✅ Database migration checked / tables created.
🚀 Wedding Planner Golang Backend listening on http://localhost:8080
📌 Supabase Postgres ready | API endpoints: /api and REST routes
```

---

## 🌐 5. Menghubungkan Frontend Vue ke Backend Golang

Frontend telah dirancang 100% kompatibel dengan backend Golang ini. Cukup ubah environment variable di folder `frontend`:

Buka file `frontend/.env` dan ubah:
```env
# Sebelumnya (Google Apps Script):
# VITE_API_URL=https://script.google.com/macros/s/.../exec

# Ubah ke Backend Golang lokal:
VITE_API_URL=http://localhost:8080/api
```

Jalankan frontend:
```bash
cd frontend
npm run dev
```

Buka aplikasi di browser (biasanya `http://localhost:5173`). Login menggunakan akun dari database:
- **Akun 1**: Username `admin`, Password `admin123`
- **Akun 2**: Username `user`, Password `user123`
