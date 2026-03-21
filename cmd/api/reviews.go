package main

import (
	"context"
	"net/http"
	"time"

	"github.com/lib/pq"
)

func (app *application) createReview(w http.ResponseWriter, r *http.Request) {
	var input Review
	if err := app.readJSON(r, &input); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `INSERT INTO reviews (user_id, dish_id, rating, comment) VALUES ($1, $2, $3, $4) RETURNING id, created_at`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.QueryRowContext(ctx, query, input.UserID, input.DishID, input.Rating, input.Comment).Scan(&input.ID, &input.CreatedAt)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23514" {
			app.badRequest(w, "Invalid rating: must be between 1 and 5")
			return
		}
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"review": input}, nil)
}
