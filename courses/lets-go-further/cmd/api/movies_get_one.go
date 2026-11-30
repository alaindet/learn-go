package main

import (
	"net/http"
	"time"

	"app/internal/data/movie"
	"app/internal/helpers"
)

func handleGetMovie(app *application) http.Handler {
	type responseData struct {
		Movie movie.Movie `json:"movie"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := helpers.ReadInt64Param(r, "id")
		if err != nil {
			app.httpErr.NotFound(w, r, err)
			return
		}

		movie := movie.Movie{
			ID:        id,
			CreatedAt: time.Now(),
			Title:     "Casablanca",
			Runtime:   102,
			Genres:    []string{"drama", "romance", "war"},
			Version:   1,
		}

		err = helpers.WriteJSON(w, http.StatusOK, responseData{Movie: movie}, nil)
		if err != nil {
			app.httpErr.InternalServerError(w, r, err)
		}
	})
}
