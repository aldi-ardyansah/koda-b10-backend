package main

import (
	"database/sql"
	"log"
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
	GenreName   string    `json:"genre_name,omitempty"`
}

var users []User

func connectDatabase() *sql.DB {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL belum diatur")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	log.Println("PostgreSQL connected!")

	return db
}

func managePermission() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("x-permission") != "manage" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Permission denied",
			})
			return
		}

		c.Next()
	}
}

func register(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}

	if user.Name == "" || user.Email == "" || user.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "All fields are required"})
		return
	}

	for _, existingUser := range users {
		if existingUser.Email == user.Email {
			c.JSON(http.StatusConflict, gin.H{"message": "Email already registered"})
			return
		}
	}

	users = append(users, user)

	c.JSON(http.StatusCreated, gin.H{"message": "Register successful"})
}

func login(c *gin.Context) {
	var input User

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}

	for _, user := range users {
		if user.Email == input.Email && user.Password == input.Password {
			c.JSON(http.StatusOK, gin.H{
				"message": "Login successful",
				"user": gin.H{
					"name":  user.Name,
					"email": user.Email,
				},
			})
			return
		}
	}

	c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid email or password"})
}

func getMovieByID(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var movie Movie

		query := `
			SELECT m.id, m.title, m.release_date, m.rating,
			       m.director_id, m.genre_id, g.name
			FROM movies m
			JOIN genres g ON m.genre_id = g.id
			WHERE m.id = $1
		`

		err := db.QueryRow(query, c.Param("id")).Scan(
			&movie.ID,
			&movie.Title,
			&movie.ReleaseDate,
			&movie.Rating,
			&movie.DirectorID,
			&movie.GenreID,
			&movie.GenreName,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"message": "Movie not found"})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to retrieve movie"})
			return
		}

		c.JSON(http.StatusOK, movie)
	}
}

func getMovies(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := `
			SELECT m.id, m.title, m.release_date, m.rating,
			       m.director_id, m.genre_id, g.name
			FROM movies m
			JOIN genres g ON m.genre_id = g.id
			WHERE m.title ILIKE $1 AND g.name ILIKE $2
			ORDER BY m.id ASC
		`

		rows, err := db.Query(
			query,
			"%"+c.Query("title")+"%",
			"%"+c.Query("genre")+"%",
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to retrieve movies"})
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
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to read movie data"})
				return
			}

			movies = append(movies, movie)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to process movies"})
			return
		}

		c.JSON(http.StatusOK, movies)
	}
}

func validateMovie(movie Movie) bool {
	return movie.Title != "" &&
		movie.DirectorID > 0 &&
		movie.GenreID > 0 &&
		movie.Rating >= 0 &&
		movie.Rating <= 10 &&
		!movie.ReleaseDate.IsZero()
}

func createMovie(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var movie Movie

		if err := c.ShouldBindJSON(&movie); err != nil || !validateMovie(movie) {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid movie data"})
			return
		}

		query := `
			INSERT INTO movies (title, release_date, rating, director_id, genre_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`

		err := db.QueryRow(
			query,
			movie.Title,
			movie.ReleaseDate,
			movie.Rating,
			movie.DirectorID,
			movie.GenreID,
		).Scan(&movie.ID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create movie"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Movie created successfully",
			"data":    movie,
		})
	}
}

func updateMovie(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var movie Movie

		if err := c.ShouldBindJSON(&movie); err != nil || !validateMovie(movie) {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid movie data"})
			return
		}

		query := `
			UPDATE movies
			SET title = $1, release_date = $2, rating = $3,
			    director_id = $4, genre_id = $5
			WHERE id = $6
		`

		result, err := db.Exec(
			query,
			movie.Title,
			movie.ReleaseDate,
			movie.Rating,
			movie.DirectorID,
			movie.GenreID,
			c.Param("id"),
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update movie"})
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to check update"})
			return
		}

		if affected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"message": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Movie updated successfully"})
	}
}

func main() {
	db := connectDatabase()
	defer db.Close()

	router := gin.Default()

	router.POST("/register", register)
	router.POST("/login", login)

	router.GET("/movies", getMovies(db))
	router.GET("/movies/:id", getMovieByID(db))

	router.POST("/movies", managePermission(), createMovie(db))
	router.PUT("/movies/:id", managePermission(), updateMovie(db))

	if err := router.Run("localhost:9000"); err != nil {
		log.Fatal(err)
	}
}
