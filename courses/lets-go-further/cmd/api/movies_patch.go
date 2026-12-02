package main

import (
	"app/internal/data/movie"
	"app/internal/helpers"
	"errors"
	"net/http"
)

func handlePatchMovie(app *application) http.Handler {
	type requestData struct {
		Title   *string        `json:"title"`
		Year    *int           `json:"year"`
		Runtime *movie.Runtime `json:"runtime"`
		Genres  []string       `json:"genres"`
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

		if input.Title != nil {
			movieEntity.Title = *input.Title
		}

		if input.Year != nil {
			movieEntity.Year = *input.Year
		}

		if input.Runtime != nil {
			movieEntity.Runtime = *input.Runtime
		}

		if input.Genres != nil {
			movieEntity.Genres = input.Genres
		}

		if errs := movieEntity.Validate(); len(errs) > 0 {
			app.httpErr.FailedValidation(w, r, errs)
			return
		}

		patchedMovie, err := app.models.Movies.Update(movieEntity)
		if err != nil {
			switch {
			case errors.Is(err, movie.ErrEditConflict):
				app.httpErr.Conflict(w, r, err)
			default:
				app.httpErr.InternalServerError(w, r, err)
			}
			return
		}

		patchedDto := map[string]any{
			"message": "Movie partially updated",
			"movie":   patchedMovie,
		}

		err = helpers.WriteJSON(w, http.StatusOK, patchedDto, nil)
		if err != nil {
			app.httpErr.InternalServerError(w, r, err)
			return
		}
	})
}
