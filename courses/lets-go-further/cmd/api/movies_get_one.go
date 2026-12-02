package main

import (
	"errors"
	"net/http"

	"app/internal/data/movie"
	"app/internal/helpers"
)

func handleGetMovie(app *application) http.Handler {
	type responseData struct {
		Movie movie.Movie `json:"movie"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := helpers.ReadInt64RouteParam(r, "id")
		if err != nil {
			app.httpErr.NotFound(w, r, err)
			return
		}

		movieEntity, err := app.models.Movies.Get(id)
		if err != nil {
			switch {
			case errors.Is(err, movie.ErrMovieNotFound):
				app.httpErr.NotFound(w, r, err)
			default:
				app.httpErr.InternalServerError(w, r, err)
			}
			return
		}

		payload := responseData{Movie: movieEntity}
		if err := helpers.WriteJSON(w, http.StatusOK, payload, nil); err != nil {
			app.httpErr.InternalServerError(w, r, err)
		}
	})
}
