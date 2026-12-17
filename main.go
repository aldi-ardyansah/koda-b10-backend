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

func connectDB() *sql.DB {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("PostgreSQL connected!")
	return db
}

func response(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"message": message})
}

func managePermission() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("x-permission") != "manage" {
			response(c, http.StatusForbidden, "Permission denied")
			c.Abort()
			return
		}
		c.Next()
	}
}

func register(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil ||
		user.Name == "" || user.Email == "" || user.Password == "" {
		response(c, http.StatusBadRequest, "Invalid user data")
		return
	}

	for _, u := range users {
		if u.Email == user.Email {
			response(c, http.StatusConflict, "Email already registered")
			return
		}
	}

	users = append(users, user)
	response(c, http.StatusCreated, "Register successful")
}

func login(c *gin.Context) {
	var input User

	if err := c.ShouldBindJSON(&input); err != nil {
		response(c, http.StatusBadRequest, "Invalid request")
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

	response(c, http.StatusUnauthorized, "Invalid email or password")
}

const movieQuery = `
	SELECT m.id, m.title, m.release_date, m.rating,
	       m.director_id, m.genre_id, g.name
	FROM movies m
	JOIN genres g ON m.genre_id = g.id
`

func scanMovie(row interface {
	Scan(...any) error
}) (Movie, error) {
	var m Movie
	err := row.Scan(
		&m.ID, &m.Title, &m.ReleaseDate, &m.Rating,
		&m.DirectorID, &m.GenreID, &m.GenreName,
	)
	return m, err
}

func getMovies(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(
			movieQuery+`
			WHERE m.title ILIKE $1 AND g.name ILIKE $2
			ORDER BY m.id`,
			"%"+c.Query("title")+"%",
			"%"+c.Query("genre")+"%",
		)
		if err != nil {
			response(c, http.StatusInternalServerError, "Failed to retrieve movies")
			return
		}
		defer rows.Close()

		movies := []Movie{}

		for rows.Next() {
			m, err := scanMovie(rows)
			if err != nil {
				response(c, http.StatusInternalServerError, "Failed to read movies")
				return
			}
			movies = append(movies, m)
		}

		if err := rows.Err(); err != nil {
			response(c, http.StatusInternalServerError, "Failed to read movies")
			return
		}

		c.JSON(http.StatusOK, movies)
	}
}

func getMovieByID(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		movie, err := scanMovie(db.QueryRow(
			movieQuery+"WHERE m.id = $1",
			c.Param("id"),
		))

		if err == sql.ErrNoRows {
			response(c, http.StatusNotFound, "Movie not found")
			return
		}
		if err != nil {
			response(c, http.StatusInternalServerError, "Failed to retrieve movie")
			return
		}

		c.JSON(http.StatusOK, movie)
	}
}

func validateMovie(m Movie) bool {
	return m.Title != "" &&
		m.DirectorID > 0 &&
		m.GenreID > 0 &&
		m.Rating >= 0 &&
		m.Rating <= 10 &&
		!m.ReleaseDate.IsZero()
}

func createMovie(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var m Movie

		if err := c.ShouldBindJSON(&m); err != nil || !validateMovie(m) {
			response(c, http.StatusBadRequest, "Invalid movie data")
			return
		}

		err := db.QueryRow(`
			INSERT INTO movies (title, release_date, rating, director_id, genre_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id`,
			m.Title, m.ReleaseDate, m.Rating, m.DirectorID, m.GenreID,
		).Scan(&m.ID)

		if err != nil {
			response(c, http.StatusInternalServerError, "Failed to create movie")
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Movie created successfully",
			"data":    m,
		})
	}
}

func updateMovie(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var m Movie

		if err := c.ShouldBindJSON(&m); err != nil || !validateMovie(m) {
			response(c, http.StatusBadRequest, "Invalid movie data")
			return
		}

		result, err := db.Exec(`
			UPDATE movies
			SET title=$1, release_date=$2, rating=$3,
			    director_id=$4, genre_id=$5
			WHERE id=$6`,
			m.Title, m.ReleaseDate, m.Rating,
			m.DirectorID, m.GenreID, c.Param("id"),
		)

		if err != nil {
			response(c, http.StatusInternalServerError, "Failed to update movie")
			return
		}

		affected, err := result.RowsAffected()
		if err != nil {
			response(c, http.StatusInternalServerError, "Failed to check update")
			return
		}

		if affected == 0 {
			response(c, http.StatusNotFound, "Movie not found")
			return
		}

		response(c, http.StatusOK, "Movie updated successfully")
	}
}

func main() {
	db := connectDB()
	defer db.Close()

	r := gin.Default()

	r.POST("/register", register)
	r.POST("/login", login)

	r.GET("/movies", getMovies(db))
	r.GET("/movies/:id", getMovieByID(db))

	movies := r.Group("/movies", managePermission())
	movies.POST("", createMovie(db))
	movies.PUT("/:id", updateMovie(db))

	if err := r.Run("localhost:9000"); err != nil {
		log.Fatal(err)
	}
}
