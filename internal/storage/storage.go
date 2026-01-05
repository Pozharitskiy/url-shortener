package storage

import "errors"

var (
	ErrURLNotFound = errors.New("url not found")
	ErrURLExists   = errors.New("url already exists")
)

type URLStorage interface {
	SaveURL(shortURL, originalURL string) (int64, error)
	GetURL(shortURL string) (string, error)
}
