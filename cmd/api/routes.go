package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/users", app.usersHandler)
	mux.HandleFunc("/restaurants", app.restaurantsHandler)
	mux.HandleFunc("/restaurants/", app.restaurantDetailHandler)
	mux.HandleFunc("/dishes", app.dishesHandler)
	mux.HandleFunc("/reviews", app.reviewsHandler)
	mux.HandleFunc("/health", app.health)
	mux.HandleFunc("/headers", app.echoHeaders)

	return mux
}

func (app *application) usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		app.createUser(w, r)
	default:
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *application) restaurantsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.listRestaurants(w, r)
	case http.MethodPost:
		app.createRestaurant(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *application) restaurantDetailHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.getRestaurant(w, r)
	default:
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *application) dishesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		app.createDish(w, r)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (app *application) reviewsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		app.createReview(w, r)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
