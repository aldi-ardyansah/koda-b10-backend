package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/dto"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrMovieNotFound = errors.New("movie not found")

type MoviesRepository struct {
	db *pgxpool.Pool
}

func NewMoviesRepository(db *pgxpool.Pool) *MoviesRepository {
	return &MoviesRepository{db: db}
}

const movieSelect = `
	SELECT m.id, m.title, m.release_date, m.rating,
	       m.director_id, d.first_name, d.last_name,
	       m.genre_id, g.name
	FROM movies m
	JOIN directors d ON d.id = m.director_id
	JOIN genres g ON g.id = m.genre_id
`

func scanMovie(row rowScanner) (model.Movie, error) {
	var movie model.Movie

	err := row.Scan(
		&movie.ID,
		&movie.Title,
		&movie.ReleaseDate,
		&movie.Rating,
		&movie.DirectorID,
		&movie.DirectorFirstName,
		&movie.DirectorLastName,
		&movie.GenreID,
		&movie.GenreName,
	)

	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			return model.Movie{}, ErrMovieNotFound
		}

		return model.Movie{}, err
	}

	return movie, nil
}

func (r *MoviesRepository) GetAll(
	ctx context.Context,
	params *dto.MoviesSearchParams,
) ([]model.Movie, error) {
	query := movieSelect + `
		WHERE ($1::text IS NULL OR m.title ILIKE '%' || $1 || '%')
		  AND ($2::text IS NULL OR g.name ILIKE '%' || $2 || '%')
		ORDER BY m.id
	`

	rows, err := r.db.Query(ctx, query, params.Title, params.Genre)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := make([]model.Movie, 0)

	for rows.Next() {
		var movie model.Movie

		err := rows.Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseDate,
			&movie.Rating,
			&movie.DirectorID,
			&movie.DirectorFirstName,
			&movie.DirectorLastName,
			&movie.GenreID,
			&movie.GenreName,
		)

		if err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	return movies, rows.Err()
}

func (r *MoviesRepository) GetByID(
	ctx context.Context,
	id int,
) (model.Movie, error) {
	query := movieSelect + ` WHERE m.id = $1`

	return scanMovie(r.db.QueryRow(ctx, query, id))
}

func (r *MoviesRepository) Create(
	ctx context.Context,
	body dto.MovieBody,
) (model.Movie, error) {
	query := `
		INSERT INTO movies (
			title, release_date, rating, director_id, genre_id
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var id int

	err := r.db.QueryRow(
		ctx,
		query,
		body.Title,
		body.ReleaseDate,
		body.Rating,
		body.DirectorID,
		body.GenreID,
	).Scan(&id)

	if err != nil {
		return model.Movie{}, err
	}

	return r.GetByID(ctx, id)
}

func (r *MoviesRepository) UpdateByID(
	ctx context.Context,
	id int,
	body dto.MovieBody,
) (model.Movie, error) {
	query := `
		UPDATE movies
		SET title = COALESCE($1, title),
		    release_date = COALESCE($2, release_date),
		    rating = COALESCE($3, rating),
		    director_id = COALESCE($4, director_id),
		    genre_id = COALESCE($5, genre_id)
		WHERE id = $6
		RETURNING id
	`

	var updatedID int

	err := r.db.QueryRow(
		ctx,
		query,
		body.Title,
		body.ReleaseDate,
		body.Rating,
		body.DirectorID,
		body.GenreID,
		id,
	).Scan(&updatedID)

	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			return model.Movie{}, ErrMovieNotFound
		}
		return model.Movie{}, err
	}

	return r.GetByID(ctx, updatedID)
}
