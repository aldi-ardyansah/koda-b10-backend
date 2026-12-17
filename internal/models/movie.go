package models

import (
	"database/sql"
	"time"
)

type Movie struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	ReleaseDate time.Time `json:"release_date"`
	Rating      float64   `json:"rating"`
	DirectorID  int       `json:"director_id"`
	GenreID     int       `json:"genre_id"`
	GenreName   string    `json:"genre_name,omitempty"`
}

const movieQuery = `
	SELECT m.id, m.title, m.release_date, m.rating,
	       m.director_id, m.genre_id, g.name
	FROM movies m
	JOIN genres g ON m.genre_id = g.id
`

func scanMovie(row interface{ Scan(...any) error }) (Movie, error) {
	var movie Movie

	err := row.Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseDate,
		&movie.Rating,
		&movie.DirectorID,
		&movie.GenreID,
		&movie.GenreName,
	)

	return movie, err
}

func GetMovies(db *sql.DB, title, genre string) ([]Movie, error) {
	rows, err := db.Query(
		movieQuery+`
		WHERE m.title ILIKE $1 AND g.name ILIKE $2
		ORDER BY m.id`,
		"%"+title+"%",
		"%"+genre+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := []Movie{}

	for rows.Next() {
		movie, err := scanMovie(rows)
		if err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil
}

func GetMovieByID(db *sql.DB, id int) (Movie, error) {
	return scanMovie(db.QueryRow(
		movieQuery+" WHERE m.id = $1",
		id,
	))
}

func CreateMovie(db *sql.DB, movie *Movie) error {
	return db.QueryRow(`
		INSERT INTO movies (
			title, release_date, rating, director_id, genre_id
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		movie.Title,
		movie.ReleaseDate,
		movie.Rating,
		movie.DirectorID,
		movie.GenreID,
	).Scan(&movie.ID)
}

func UpdateMovie(db *sql.DB, movie Movie) (int64, error) {
	result, err := db.Exec(`
		UPDATE movies
		SET title = $1,
		    release_date = $2,
		    rating = $3,
		    director_id = $4,
		    genre_id = $5
		WHERE id = $6`,
		movie.Title,
		movie.ReleaseDate,
		movie.Rating,
		movie.DirectorID,
		movie.GenreID,
		movie.ID,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
