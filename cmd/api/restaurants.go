package main

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (app *application) listRestaurants(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, name, location, cuisine_type, created_at FROM restaurants ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var restaurants []Restaurant
	for rows.Next() {
		var res Restaurant
		rows.Scan(&res.ID, &res.Name, &res.Location, &res.CuisineType, &res.CreatedAt)
		restaurants = append(restaurants, res)
	}

	app.writeJSON(w, http.StatusOK, envelope{"restaurants": restaurants}, nil)
}

func (app *application) createRestaurant(w http.ResponseWriter, r *http.Request) {
	var input Restaurant
	if err := app.readJSON(r, &input); err != nil {
		app.badRequest(w, err.Error())
		return
	}

	query := `INSERT INTO restaurants (name, location, cuisine_type) VALUES ($1,$2,$3) RETURNING id, created_at`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err := app.db.QueryRowContext(ctx, query, input.Name, input.Location, input.CuisineType).Scan(&input.ID, &input.CreatedAt)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"restaurant": input}, nil)
}

func (app *application) getRestaurant(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/restaurants/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil || id <= 0 {
		app.badRequest(w, "invalid restaurant id")
		return
	}

	query := `SELECT id, name, location, cuisine_type, created_at FROM restaurants WHERE id=$1`

	var res Restaurant
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, id).Scan(&res.ID, &res.Name, &res.Location, &res.CuisineType, &res.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"restaurant": res}, nil)
}
