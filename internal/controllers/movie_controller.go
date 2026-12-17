package controllers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/models"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/views"
	"github.com/gin-gonic/gin"
)

func validateMovie(movie models.Movie) bool {
	return movie.Title != "" &&
		movie.DirectorID > 0 &&
		movie.GenreID > 0 &&
		movie.Rating >= 0 &&
		movie.Rating <= 10 &&
		!movie.ReleaseDate.IsZero()
}

func GetMovies(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		movies, err := models.GetMovies(
			db,
			c.Query("title"),
			c.Query("genre"),
		)

		if err != nil {
			views.Response(
				c,
				http.StatusInternalServerError,
				"Failed to retrieve movies",
			)
			return
		}

		c.JSON(http.StatusOK, movies)
	}
}

func GetMovieByID(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id <= 0 {
			views.Response(
				c,
				http.StatusBadRequest,
				"Invalid movie ID",
			)
			return
		}

		movie, err := models.GetMovieByID(db, id)

		if err == sql.ErrNoRows {
			views.Response(
				c,
				http.StatusNotFound,
				"Movie not found",
			)
			return
		}

		if err != nil {
			views.Response(
				c,
				http.StatusInternalServerError,
				"Failed to retrieve movie",
			)
			return
		}

		c.JSON(http.StatusOK, movie)
	}
}

func CreateMovie(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var movie models.Movie

		if err := c.ShouldBindJSON(&movie); err != nil ||
			!validateMovie(movie) {

			views.Response(
				c,
				http.StatusBadRequest,
				"Invalid movie data",
			)
			return
		}

		if err := models.CreateMovie(db, &movie); err != nil {
			views.Response(
				c,
				http.StatusInternalServerError,
				"Failed to create movie",
			)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Movie created successfully",
			"data":    movie,
		})
	}
}

func UpdateMovie(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id <= 0 {
			views.Response(
				c,
				http.StatusBadRequest,
				"Invalid movie ID",
			)
			return
		}

		var movie models.Movie

		if err := c.ShouldBindJSON(&movie); err != nil ||
			!validateMovie(movie) {

			views.Response(
				c,
				http.StatusBadRequest,
				"Invalid movie data",
			)
			return
		}

		movie.ID = id

		affected, err := models.UpdateMovie(db, movie)

		if err != nil {
			views.Response(
				c,
				http.StatusInternalServerError,
				"Failed to update movie",
			)
			return
		}

		if affected == 0 {
			views.Response(
				c,
				http.StatusNotFound,
				"Movie not found",
			)
			return
		}

		views.Response(
			c,
			http.StatusOK,
			"Movie updated successfully",
		)
	}
}
