package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB initializes PostgreSQL connection to Supabase
func InitDB(dataSourceName string) (*sql.DB, error) {
	if dataSourceName == "" {
		return nil, fmt.Errorf("DATABASE_URL connection string is empty")
	}

	db, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("error opening database connection: %w", err)
	}

	// Supabase recommends connection pooling settings for serverless / cloud apps
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error pinging database (check DATABASE_URL / Supabase credentials): %w", err)
	}

	DB = db
	log.Println("✅ Successfully connected to Supabase PostgreSQL!")
	return db, nil
}

// AutoMigrate creates tables if they do not exist
func AutoMigrate(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id_user BIGSERIAL PRIMARY KEY,
			username VARCHAR(100) UNIQUE NOT NULL,
			password VARCHAR(32) NOT NULL,
			name VARCHAR(255) NOT NULL,
			role VARCHAR(50) DEFAULT 'admin',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`ALTER TABLE users ALTER COLUMN password TYPE VARCHAR(32);`,
		`CREATE TABLE IF NOT EXISTS pengantin (
			id BIGSERIAL PRIMARY KEY,
			id_user BIGINT UNIQUE REFERENCES users(id_user) ON DELETE CASCADE,
			calon_pengantin_pria VARCHAR(255) DEFAULT '',
			calon_pengantin_wanita VARCHAR(255) DEFAULT '',
			tanggal_pernikahan VARCHAR(100) DEFAULT '',
			lokasi TEXT DEFAULT '',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS tamu (
			id BIGINT PRIMARY KEY,
			id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
			nama_tamu VARCHAR(255) NOT NULL,
			kategori VARCHAR(100) DEFAULT '',
			kontak VARCHAR(100) DEFAULT '',
			konfirmasi VARCHAR(50) DEFAULT 'Pending',
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS transaksi (
			id_transaksi BIGINT PRIMARY KEY,
			id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
			tanggal VARCHAR(50) NOT NULL,
			keterangan TEXT NOT NULL,
			kategori VARCHAR(100) DEFAULT '',
			kredit_debit NUMERIC(15, 2) NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS rencana (
			id BIGINT PRIMARY KEY,
			id_user BIGINT REFERENCES users(id_user) ON DELETE CASCADE,
			tugas_rencana TEXT NOT NULL,
			tgl_deadline VARCHAR(50) DEFAULT '',
			status VARCHAR(50) DEFAULT 'pending',
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_pengantin_user ON pengantin(id_user);`,
		`CREATE INDEX IF NOT EXISTS idx_tamu_user ON tamu(id_user);`,
		`CREATE INDEX IF NOT EXISTS idx_transaksi_user ON transaksi(id_user);`,
		`CREATE INDEX IF NOT EXISTS idx_rencana_user ON rencana(id_user);`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("error running migration: %w", err)
		}
	}

	log.Println("✅ Database migration checked / tables created.")
	return nil
}
