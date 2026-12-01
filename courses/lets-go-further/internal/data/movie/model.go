package movie

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

type Model struct {
	DB *sql.DB
}

var (
	ErrMovieNotFound = errors.New("movie not found")
	ErrEditConflict  = errors.New("edit conflict")
)

func (m Model) Insert(movie Movie) (Movie, error) {
	query := `
		INSERT INTO movies (
			title,
			year,
			runtime,
			genres
		)
		VALUES (
			$1,
			$2,
			$3,
			$4
		)
		RETURNING
			id,
			created_at,
			version
	`

	args := []any{
		movie.Title,
		movie.Year,
		movie.Runtime,
		pq.Array(movie.Genres),
	}

	err := m.DB.QueryRow(query, args...).Scan(
		&movie.ID,
		&movie.CreatedAt,
		&movie.Version,
	)

	return movie, err
}

func (m Model) Get(id int64) (Movie, error) {

	var movie Movie

	if id < 1 {
		return movie, ErrMovieNotFound
	}

	query := `
		SELECT
			id,
			created_at,
			title,
			year,
			runtime,
			genres,
			version
		FROM
			movies
		WHERE
			id = $1
	`

	err := m.DB.QueryRow(query, id).Scan(
		&movie.ID,
		&movie.CreatedAt,
		&movie.Title,
		&movie.Year,
		&movie.Runtime,
		pq.Array(&movie.Genres),
		&movie.Version,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return movie, ErrMovieNotFound
		}
		return movie, err
	}

	return movie, nil
}

func (m Model) Update(movie Movie) (Movie, error) {
	query := `
		UPDATE movies
		SET
			title = $1,
			year = $2,
			runtime = $3,
			genres = $4,
			version = version + 1
		WHERE
			id = $5 AND version = $6
		RETURNING
			version
	`

	args := []any{
		movie.Title,
		movie.Year,
		movie.Runtime,
		pq.Array(movie.Genres),
		movie.ID,
		movie.Version,
	}

	err := m.DB.QueryRow(query, args...).Scan(&movie.Version)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return movie, ErrEditConflict
		}
		return movie, err
	}

	return movie, err
}

func (m Model) Delete(id int64) error {
	if id < 1 {
		return ErrMovieNotFound
	}

	query := `DELETE FROM movies WHERE id = $1`
	result, err := m.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrMovieNotFound
	}

	return nil
}
