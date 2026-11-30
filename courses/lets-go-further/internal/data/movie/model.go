package movie

import (
	"database/sql"

	"github.com/lib/pq"
)

type Model struct {
	DB *sql.DB
}

func (m Model) Insert(movie Movie) (Movie, error) {
	query := `
		INSERT INTO movies (title, year, runtime, genres)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, version
	`

	params := []any{
		movie.Title,
		movie.Year,
		movie.Runtime,
		pq.Array(movie.Genres),
	}

	err := m.DB.QueryRow(query, params...).Scan(
		&movie.ID,
		&movie.CreatedAt,
		&movie.Version,
	)

	return movie, err
}

func (m Model) Get(id int64) (Movie, error) {
	return Movie{}, nil
}

func (m Model) Update(id int64) (Movie, error) {
	return Movie{}, nil
}

func (m Model) Delete(id int64) error {
	return nil
}
