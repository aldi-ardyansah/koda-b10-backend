package main

import (
	"database/sql"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type User struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Movie struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	ReleaseDate time.Time `json:"release_date"`
	Rating      float64   `json:"rating"`
	DirectorID  int       `json:"director_id"`
	GenreID     int       `json:"genre_id"`
	GenreName   string    `json:"genre_name"`
}

var users []User

func managePermission(c *gin.Context) {
	if c.GetHeader("x-permission") != "manage" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Permission denied",
		})
		c.Abort()
		return
	}

	c.Next()
}

func main() {
	r := gin.Default()

	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		panic(err)
	}

	// REGISTER
	r.POST("/register", func(c *gin.Context) {
		var user User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		if user.Name == "" || user.Email == "" || len(user.Password) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user data"})
			return
		}

		users = append(users, user)

		c.JSON(http.StatusCreated, gin.H{"message": "Register successful"})
	})

	// LOGIN
	r.POST("/login", func(c *gin.Context) {
		var input User

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		for _, user := range users {
			if user.Email == input.Email && user.Password == input.Password {
				c.JSON(http.StatusOK, gin.H{"message": "Login successful"})
				return
			}
		}

		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
	})

	// GET MOVIE BY ID
	r.GET("/movies/:id", func(c *gin.Context) {
		var movie Movie

		err := db.QueryRow(`
			SELECT m.id, m.title, m.release_date, m.rating,
			       m.director_id, m.genre_id, g.name
			FROM movies m
			JOIN genres g ON g.id = m.genre_id
			WHERE m.id = $1
		`, c.Param("id")).Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseDate,
			&movie.Rating,
			&movie.DirectorID,
			&movie.GenreID,
			&movie.GenreName,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get movie"})
			return
		}

		c.JSON(http.StatusOK, movie)
	})

	// SEARCH MOVIES
	r.GET("/movies", func(c *gin.Context) {
		rows, err := db.Query(`
			SELECT m.id, m.title, m.release_date, m.rating,
			       m.director_id, m.genre_id, g.name
			FROM movies m
			JOIN genres g ON g.id = m.genre_id
			WHERE m.title ILIKE $1 AND g.name ILIKE $2
			ORDER BY m.id
		`, "%"+c.Query("title")+"%", "%"+c.Query("genre")+"%")

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search movies"})
			return
		}
		defer rows.Close()

		movies := []Movie{}

		for rows.Next() {
			var movie Movie

			if err := rows.Scan(
				&movie.ID,
				&movie.Title,
				&movie.ReleaseDate,
				&movie.Rating,
				&movie.DirectorID,
				&movie.GenreID,
				&movie.GenreName,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read movies"})
				return
			}

			movies = append(movies, movie)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read movies"})
			return
		}

		c.JSON(http.StatusOK, movies)
	})

	// CREATE MOVIE
	r.POST("/movies", managePermission, func(c *gin.Context) {
		var movie Movie

		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		if movie.Title == "" || movie.DirectorID <= 0 || movie.GenreID <= 0 ||
			movie.ReleaseDate.IsZero() || movie.Rating < 0 || movie.Rating > 10 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid movie data"})
			return
		}

		err := db.QueryRow(`
			INSERT INTO movies (title, release_date, rating, director_id, genre_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`,
			movie.Title,
			movie.ReleaseDate,
			movie.Rating,
			movie.DirectorID,
			movie.GenreID,
		).Scan(&movie.ID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create movie"})
			return
		}

		c.JSON(http.StatusCreated, movie)
	})

	// UPDATE MOVIE
	r.PUT("/movies/:id", managePermission, func(c *gin.Context) {
		var movie Movie

		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		if movie.Title == "" || movie.DirectorID <= 0 || movie.GenreID <= 0 ||
			movie.ReleaseDate.IsZero() || movie.Rating < 0 || movie.Rating > 10 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid movie data"})
			return
		}

		result, err := db.Exec(`
			UPDATE movies
			SET title = $1, release_date = $2, rating = $3,
			    director_id = $4, genre_id = $5
			WHERE id = $6
		`,
			movie.Title,
			movie.ReleaseDate,
			movie.Rating,
			movie.DirectorID,
			movie.GenreID,
			c.Param("id"),
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update movie"})
			return
		}

		affected, _ := result.RowsAffected()

		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Movie updated successfully"})
	})

	r.Run("localhost:9000")
}
