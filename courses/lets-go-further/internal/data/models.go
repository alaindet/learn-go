package data

import (
	"app/internal/data/movie"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type Models struct {
	Movies movie.Model
}

func NewModels(
	db *sql.DB,
	readTimeout time.Duration,
	writeTimeout time.Duration,
) Models {
	return Models{
		Movies: movie.Model{
			DB:           db,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
		},
	}
}
