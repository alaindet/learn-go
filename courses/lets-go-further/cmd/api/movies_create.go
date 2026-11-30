package main

import (
	"fmt"
	"net/http"

	"app/internal/data/movie"
	"app/internal/helpers"
)

func handleCreateMovie(app *application) http.Handler {
	type requestData struct {
		Title   string        `json:"title"`
		Year    int           `json:"year"`
		Runtime movie.Runtime `json:"runtime"`
		Genres  []string      `json:"genres"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		input, err := helpers.ReadJSON[requestData](w, r)
		if err != nil {
			app.httpErr.BadRequest(w, r, err)
			return
		}

		movie := movie.Movie{
			Title:   input.Title,
			Year:    input.Year,
			Runtime: input.Runtime,
			Genres:  input.Genres,
		}

		if errs := movie.Validate(); len(errs) > 0 {
			app.httpErr.FailedValidation(w, r, errs)
			return
		}

		createdMovie, err := app.models.Movies.Insert(movie)
		if err != nil {
			app.httpErr.InternalServerError(w, r, err)
			return
		}

		createdDto := map[string]any{
			"message": "Movie created",
			"movie":   createdMovie,
		}

		headers := make(http.Header)
		headers.Set("Location", fmt.Sprintf("/v1/movies/%d", createdMovie.ID))

		err = helpers.WriteJSON(w, http.StatusCreated, createdDto, headers)
		if err != nil {
			app.httpErr.InternalServerError(w, r, err)
			return
		}
	})
}
