package model

import "time"

type Movie struct {
	ID                int       `json:"id"`
	Title             string    `json:"title"`
	ReleaseDate       time.Time `json:"releaseDate"`
	Rating            float64   `json:"rating"`
	DirectorID        int       `json:"directorId"`
	DirectorFirstName string    `json:"directorFirstName"`
	DirectorLastName  string    `json:"directorLastName"`
	GenreID           int       `json:"genreId"`
	GenreName         string    `json:"genreName"`
}
