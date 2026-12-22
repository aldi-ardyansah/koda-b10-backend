package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/dto"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/repository"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type MoviesController struct {
	service *service.MoviesService
}

func NewMoviesController(service *service.MoviesService) *MoviesController {
	return &MoviesController{service: service}
}

func (c *MoviesController) GetAll(ctx *gin.Context) {
	movies, err := c.service.GetAll(ctx.Request.Context(), ctx.Query("title"), ctx.Query("genre"))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to retrieve movies", Error: true})
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "movies retrieved", Data: movies})
}

func (c *MoviesController) GetByID(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}
	movie, err := c.service.GetByID(ctx.Request.Context(), id)
	if errors.Is(err, repository.ErrMovieNotFound) {
		ctx.JSON(http.StatusNotFound, dto.Response{Message: "movie not found", Error: true})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to retrieve movie", Error: true})
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "movie retrieved", Data: movie})
}

func (c *MoviesController) Create(ctx *gin.Context) {
	var body dto.MovieBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "invalid request body", Error: true})
		return
	}
	if message := validateMovie(body, true); message != "" {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: message, Error: true})
		return
	}

	movie, err := c.service.Create(ctx.Request.Context(), body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to create movie; check directorId and genreId", Error: true})
		return
	}
	ctx.JSON(http.StatusCreated, dto.Response{Message: "movie created", Data: movie})
}

func (c *MoviesController) UpdateByID(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}
	var body dto.MovieBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "invalid request body", Error: true})
		return
	}
	if message := validateMovie(body, false); message != "" {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: message, Error: true})
		return
	}
	if body.Title == nil && body.ReleaseDate == nil && body.Rating == nil && body.DirectorID == nil && body.GenreID == nil {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "at least one field is required", Error: true})
		return
	}

	movie, err := c.service.UpdateByID(ctx.Request.Context(), id, body)
	if errors.Is(err, repository.ErrMovieNotFound) {
		ctx.JSON(http.StatusNotFound, dto.Response{Message: "movie not found", Error: true})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to update movie", Error: true})
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "movie updated", Data: movie})
}

func parseID(ctx *gin.Context) (int, bool) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "invalid movie id", Error: true})
		return 0, false
	}
	return id, true
}

func validateMovie(body dto.MovieBody, required bool) string {
	if required && body.Title == nil {
		return "title is required"
	}
	if body.Title != nil && *body.Title == "" {
		return "title cannot be empty"
	}
	if required && body.ReleaseDate == nil {
		return "releaseDate is required"
	}
	if required && body.Rating == nil {
		return "rating is required"
	}
	if body.Rating != nil && (*body.Rating < 0 || *body.Rating > 10) {
		return "rating must be between 0 and 10"
	}
	if required && body.DirectorID == nil {
		return "directorId is required"
	}
	if body.DirectorID != nil && *body.DirectorID < 1 {
		return "directorId must be greater than 0"
	}
	if required && body.GenreID == nil {
		return "genreId is required"
	}
	if body.GenreID != nil && *body.GenreID < 1 {
		return "genreId must be greater than 0"
	}
	return ""
}
