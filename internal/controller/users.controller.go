package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/dto"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/repository"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type UsersController struct {
	service *service.UsersService
}

func NewUsersController(service *service.UsersService) *UsersController {
	return &UsersController{service: service}
}

func (c *UsersController) Register(ctx *gin.Context) {
	var body dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "invalid request body", Error: true})
		return
	}
	user, err := c.service.Register(ctx.Request.Context(), body)
	if err != nil {
		c.writeUserError(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, dto.Response{Message: "register success", Data: dto.ToUserResponse(user.ID, user.Name, user.Email)})
}

func (c *UsersController) Login(ctx *gin.Context) {
	var body dto.LoginRequest
	if err := ctx.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.Email) == "" || body.Password == "" {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "email and password are required", Error: true})
		return
	}
	user, err := c.service.Login(ctx.Request.Context(), body.Email, body.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		ctx.JSON(http.StatusUnauthorized, dto.Response{Message: err.Error(), Error: true})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to login", Error: true})
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "login success", Data: gin.H{
		"user":          dto.ToUserResponse(user.ID, user.Name, user.Email),
		"authorization": "hello",
	}})
}

func (c *UsersController) GetAll(ctx *gin.Context) {
	users, err := c.service.GetAll(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to retrieve users", Error: true})
		return
	}
	response := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		response = append(response, dto.ToUserResponse(user.ID, user.Name, user.Email))
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "users retrieved", Data: response})
}

func (c *UsersController) GetByID(ctx *gin.Context) {
	id, ok := parseUserID(ctx)
	if !ok {
		return
	}
	user, err := c.service.GetByID(ctx.Request.Context(), id)
	if errors.Is(err, repository.ErrUserNotFound) {
		ctx.JSON(http.StatusNotFound, dto.Response{Message: "user not found", Error: true})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to retrieve user", Error: true})
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "user retrieved", Data: dto.ToUserResponse(user.ID, user.Name, user.Email)})
}

func (c *UsersController) Create(ctx *gin.Context) {
	c.Register(ctx)
}

func (c *UsersController) Update(ctx *gin.Context) {
	id, ok := parseUserID(ctx)
	if !ok {
		return
	}
	var body dto.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "invalid request body", Error: true})
		return
	}
	user, err := c.service.Update(ctx.Request.Context(), id, body)
	if err != nil {
		c.writeUserError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "user updated", Data: dto.ToUserResponse(user.ID, user.Name, user.Email)})
}

func (c *UsersController) Delete(ctx *gin.Context) {
	id, ok := parseUserID(ctx)
	if !ok {
		return
	}
	if err := c.service.Delete(ctx.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, dto.Response{Message: "user not found", Error: true})
			return
		}
		ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "failed to delete user", Error: true})
		return
	}
	ctx.JSON(http.StatusOK, dto.Response{Message: "user deleted"})
}

func (c *UsersController) writeUserError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrEmailExists):
		ctx.JSON(http.StatusConflict, dto.Response{Message: err.Error(), Error: true})
	case errors.Is(err, repository.ErrUserNotFound):
		ctx.JSON(http.StatusNotFound, dto.Response{Message: err.Error(), Error: true})
	default:
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "cannot be empty") || strings.Contains(err.Error(), "valid email") {
			ctx.JSON(http.StatusBadRequest, dto.Response{Message: err.Error(), Error: true})
		} else {
			ctx.JSON(http.StatusInternalServerError, dto.Response{Message: "user operation failed", Error: true})
		}
	}
}

func parseUserID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, dto.Response{Message: "invalid user id", Error: true})
		return 0, false
	}
	return id, true
}
