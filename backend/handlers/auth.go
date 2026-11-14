package handlers

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"wedding-planner-backend/database"
	"wedding-planner-backend/models"

	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Authenticate verifies credentials and returns user and token
func Authenticate(username, password string) (*models.User, string, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	var user models.User
	var storedPassword string

	query := `SELECT id_user, username, password, name, role FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`
	err := database.DB.QueryRow(query, username).Scan(&user.IDUser, &user.Username, &storedPassword, &user.Name, &user.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", fmt.Errorf("Username atau Password salah!")
		}
		return nil, "", fmt.Errorf("Database error: %w", err)
	}

	// Verify password: support bcrypt first, fallback to plain text (for existing DB seed)
	passwordMatched := false
	if err := bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(password)); err == nil {
		passwordMatched = true
	} else if storedPassword == password {
		passwordMatched = true
	}

	if !passwordMatched {
		return nil, "", fmt.Errorf("Username atau Password salah!")
	}

	// Generate simple base64 token compatible with existing frontend session
	tokenRaw := fmt.Sprintf("%s:%d", user.Username, time.Now().UnixMilli())
	token := base64.StdEncoding.EncodeToString([]byte(tokenRaw))

	return &user, token, nil
}

// HandleLoginREST handles POST /api/auth/login
func HandleLoginREST(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	var req LoginRequest
	if err := ParseJSON(r, &req); err != nil {
		SendJSON(w, http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "Invalid request payload: " + err.Error(),
		})
		return
	}

	user, token, err := Authenticate(req.Username, req.Password)
	if err != nil {
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	SendJSON(w, http.StatusOK, models.APIResponse{
		Status: "success",
		Token:  token,
		User:   user,
	})
}
