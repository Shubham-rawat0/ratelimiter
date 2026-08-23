package controllers

import (
	"encoding/json"
	"errors"
	"net/http"

	models "github.com/Shubham-rawat0/ratelimiter/Models"
	"github.com/Shubham-rawat0/ratelimiter/limiter"
	"github.com/Shubham-rawat0/ratelimiter/queries"
	"github.com/Shubham-rawat0/ratelimiter/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CreateRequestBody struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserController interface {
	CreateUser(http.ResponseWriter, *http.Request)
	GetUser(http.ResponseWriter, *http.Request)
}

type userController struct{}

func NewUserController() UserController {
	return &userController{}
}

func (c *userController) CreateUser(w http.ResponseWriter, r *http.Request) {
	body := &CreateRequestBody{}

	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		utils.RespondWithError(w, errors.New("invalid request body"), http.StatusBadRequest)
		return
	}
	if body.Name == "" || body.Email == "" {
		utils.RespondWithError(w, errors.New("name and email are required"), http.StatusBadRequest)
		return
	}

	user := models.User{
		UserID: uuid.New(),
		Name:   body.Name,
		Email:  body.Email,
	}

	_, err := queries.GetUserByEmail(r.Context(), user)

	if err == nil {
		utils.RespondWithError(w, errors.New("user with email already exists"), http.StatusConflict)
		return
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		utils.RespondWithError(
			w,
			err,
			http.StatusInternalServerError,
		)
		return
	}

	user.Token = utils.GenerateToken(user.UserID)

	user, err = queries.CreateUser(r.Context(), user)
	if err != nil {
		utils.RespondWithError(w, err, http.StatusInternalServerError)
		return
	}
	if err := limiter.UpdateUserToken(user.UserID.String(), limiter.MAX_TOKENS); err != nil {
		utils.RespondWithError(w, errors.New("failed to initialize rate limit"), http.StatusInternalServerError)
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, user)
}

func (c *userController) GetUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(utils.UserIDContextKey{}).(uuid.UUID)
	if !ok {
		utils.RespondWithError(w, errors.New("unauthorized"), http.StatusUnauthorized)
		return
	}

	user, err := queries.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			utils.RespondWithError(w, errors.New("user not found"), http.StatusNotFound)
			return
		}
		utils.RespondWithError(w, err, http.StatusInternalServerError)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, user)
}
