package main

import (
	"encoding/json"
	"net/http"
)

func (app *application) createUser(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	// SQL from 000001_create_users_table.up.sql
	query := `INSERT INTO users (username, email, password) 
			  VALUES ($1, $2, $3) RETURNING id, created_at`

	err := app.db.QueryRow(query, user.Username, user.Email, user.Password).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
