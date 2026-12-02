package main

import (
	"app/internal/data/movie"
	"app/internal/helpers"
	"errors"
	"net/http"
)

func handleUpdateMovie(app *application) http.Handler {
	type requestData struct {
		Title   string        `json:"title"`
		Year    int           `json:"year"`
		Runtime movie.Runtime `json:"runtime"`
		Genres  []string      `json:"genres"`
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

		input, err := helpers.ReadJSON[requestData](w, r)
		if err != nil {
			app.httpErr.BadRequest(w, r, err)
			return
		}

		movieEntity.Title = input.Title
		movieEntity.Year = input.Year
		movieEntity.Runtime = input.Runtime
		movieEntity.Genres = input.Genres

		if errs := movieEntity.Validate(); len(errs) > 0 {
			app.httpErr.FailedValidation(w, r, errs)
			return
		}

		updatedMovie, err := app.models.Movies.Update(movieEntity)
		if err != nil {
			switch {
			case errors.Is(err, movie.ErrEditConflict):
				app.httpErr.Conflict(w, r, err)
			default:
				app.httpErr.InternalServerError(w, r, err)
			}
			return
		}

		updatedDto := map[string]any{
			"message": "Movie updated",
			"movie":   updatedMovie,
		}

		err = helpers.WriteJSON(w, http.StatusOK, updatedDto, nil)
		if err != nil {
			app.httpErr.InternalServerError(w, r, err)
			return
		}
	})
}
