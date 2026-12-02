package main

import (
	"app/internal/data/movie"
	"app/internal/helpers"
	"errors"
	"net/http"
)

func handleDeleteMovie(app *application) http.Handler {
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

		if err := app.models.Movies.Delete(id); err != nil {
			switch {
			case errors.Is(err, movie.ErrMovieNotFound):
				app.httpErr.NotFound(w, r, err)
			default:
				app.httpErr.InternalServerError(w, r, err)
			}
			return
		}

		deletedDto := map[string]any{
			"message": "Movie deleted",
			"movie":   movieEntity,
		}

		err = helpers.WriteJSON(w, http.StatusOK, deletedDto, nil)
		if err != nil {
			app.httpErr.InternalServerError(w, r, err)
			return
		}
	})
}
