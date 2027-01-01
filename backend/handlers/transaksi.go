package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/models"
)

// FetchTransaksi retrieves transactions filtered by idUser or returns all, ordered newest to oldest.
func FetchTransaksi(idUser int64) ([]models.Transaksi, error) {
	var rows *sql.Rows
	var err error

	if idUser > 0 {
		query := `SELECT id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit FROM transaksi WHERE id_user = $1 ORDER BY NULLIF(TRIM(tanggal), '') DESC NULLS LAST, id_transaksi DESC`
		rows, err = database.DB.Query(query, idUser)
	} else {
		query := `SELECT id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit FROM transaksi ORDER BY NULLIF(TRIM(tanggal), '') DESC NULLS LAST, id_transaksi DESC`
		rows, err = database.DB.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Transaksi, 0)
	for rows.Next() {
		var item models.Transaksi
		if err := rows.Scan(
			&item.IDTransaksi,
			(*NullInt64)(&item.IDUser),
			(*NullStr)(&item.Tanggal),
			(*NullStr)(&item.Keterangan),
			(*NullStr)(&item.Kategori),
			(*NullFloat64)(&item.KreditDebit),
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

// InsertTransaksi adds a new transaction record
func InsertTransaksi(item *models.Transaksi) error {
	if item.IDTransaksi == 0 {
		item.IDTransaksi = time.Now().UnixMilli()
	}

	query := `INSERT INTO transaksi (id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := database.DB.Exec(query, item.IDTransaksi, item.IDUser, item.Tanggal, item.Keterangan, item.Kategori, item.KreditDebit)
	return err
}

// UpdateTransaksi updates an existing transaction
func UpdateTransaksi(item *models.Transaksi) error {
	query := `UPDATE transaksi SET tanggal = $1, keterangan = $2, kategori = $3, kredit_debit = $4 WHERE id_transaksi = $5`
	res, err := database.DB.Exec(query, item.Tanggal, item.Keterangan, item.Kategori, item.KreditDebit, item.IDTransaksi)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Transaksi dengan ID %d tidak ditemukan", item.IDTransaksi)
	}
	return nil
}

// RemoveTransaksi deletes a transaction by ID
func RemoveTransaksi(idTransaksi int64) error {
	query := `DELETE FROM transaksi WHERE id_transaksi = $1`
	res, err := database.DB.Exec(query, idTransaksi)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Transaksi dengan ID %d tidak ditemukan", idTransaksi)
	}
	return nil
}

// FetchTargetTabungan retrieves the savings goal for a user (returns 0 if unset).
func FetchTargetTabungan(idUser int64) (*models.TabunganGoal, error) {
	if idUser <= 0 {
		return &models.TabunganGoal{IDUser: 0, TargetTabungan: 0}, nil
	}

	var target NullFloat64
	query := `SELECT target_tabungan FROM tabungan_goal WHERE id_user = $1`
	err := database.DB.QueryRow(query, idUser).Scan(&target)
	if err != nil {
		if err == sql.ErrNoRows {
			return &models.TabunganGoal{IDUser: idUser, TargetTabungan: 0}, nil
		}
		return nil, err
	}

	return &models.TabunganGoal{
		IDUser:         idUser,
		TargetTabungan: float64(target),
	}, nil
}

// SaveTargetTabungan inserts or updates the savings goal for a user.
func SaveTargetTabungan(idUser int64, target float64) (*models.TabunganGoal, error) {
	if idUser <= 0 {
		return nil, fmt.Errorf("id_user wajib diisi")
	}
	if target < 0 {
		return nil, fmt.Errorf("Target tabungan tidak boleh negatif")
	}

	query := `INSERT INTO tabungan_goal (id_user, target_tabungan, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (id_user) DO UPDATE
		SET target_tabungan = EXCLUDED.target_tabungan,
		    updated_at = NOW()`
	if _, err := database.DB.Exec(query, idUser, target); err != nil {
		return nil, err
	}

	return &models.TabunganGoal{
		IDUser:         idUser,
		TargetTabungan: target,
	}, nil
}

// HandleTabunganGoalREST handles REST endpoints for /api/transaksi/goal
func HandleTabunganGoalREST(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		idUser, _ := strconv.ParseInt(r.URL.Query().Get("id_user"), 10, 64)
		data, err := FetchTargetTabungan(idUser)
		if err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case http.MethodPost, http.MethodPut:
		var item models.TabunganGoal
		if err := ParseJSON(r, &item); err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		saved, err := SaveTargetTabungan(item.IDUser, item.TargetTabungan)
		if err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Target tabungan berhasil disimpan",
			Data:    saved,
		})

	default:
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
	}
}

// HandleTransaksiREST handles REST endpoints for /api/transaksi
func HandleTransaksiREST(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		idUser, _ := strconv.ParseInt(r.URL.Query().Get("id_user"), 10, 64)
		data, err := FetchTransaksi(idUser)
		if err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case http.MethodPost:
		var item models.Transaksi
		if err := ParseJSON(r, &item); err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		if err := InsertTransaksi(&item); err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Transaksi berhasil ditambahkan",
			Data:    item,
		})

	default:
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
	}
}
