package data

import (
	"app/internal/data/movie"
	"database/sql"
	"errors"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type Models struct {
	Movies movie.Model
}

func NewModels(db *sql.DB) Models {
	return Models{
		Movies: movie.Model{DB: db},
	}
}
