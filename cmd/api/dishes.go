package main

import (
	"context"
	"net/http"
	"time"
)

func (app *application) createDish(w http.ResponseWriter, r *http.Request) {
	var input Dish
	if err := app.readJSON(r, &input); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `INSERT INTO dishes (restaurant_id, name, price) VALUES ($1, $2, $3) RETURNING id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.QueryRowContext(ctx, query, input.RestaurantID, input.Name, input.Price).Scan(&input.ID)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"dish": input}, nil)
}
