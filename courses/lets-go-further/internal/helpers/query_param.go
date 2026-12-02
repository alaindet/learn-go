package helpers

import (
	"net/http"
	"net/url"
)

type QueryParamReader struct {
	values url.Values
}

func NewQueryParamReader(r *http.Request) QueryParamReader {
	return QueryParamReader{
		values: r.URL.Query(),
	}
}

func (q QueryParamReader) GetString() (string, error) {
	// TODO
	return "", nil
}

func (q QueryParamReader) GetCSV() ([]string, error) {
	// TODO
	return []string{}, nil
}

func (q QueryParamReader) GetInt() (int, error) {
	// TODO
	return 0, nil
}
