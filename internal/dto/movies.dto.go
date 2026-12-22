package dto

import "time"

type MovieBody struct {
	Title       *string    `json:"title"`
	ReleaseDate *time.Time `json:"releaseDate"`
	Rating      *float64   `json:"rating"`
	DirectorID  *int       `json:"directorId"`
	GenreID     *int       `json:"genreId"`
}

type MoviesSearchParams struct {
	Title *string
	Genre *string
}

func NewMoviesSearchParams() *MoviesSearchParams {
	return &MoviesSearchParams{}
}
