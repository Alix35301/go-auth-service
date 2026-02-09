package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/alihassan/go-auth-service/internal/middleware"
	"github.com/alihassan/go-auth-service/internal/models"
)

type ProtectedHandler struct {
	DB *sql.DB
}

func (h *ProtectedHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

	var user models.User
	err := h.DB.QueryRowContext(r.Context(),
		"SELECT id, email, created_at FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
