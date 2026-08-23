package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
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

func CreateUser(w http.ResponseWriter, r *http.Request) {
	body := &CreateRequestBody{}

	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		utils.RespondWithError(
			w,
			errors.New("wrong body"),
			http.StatusBadRequest,
		)
		return
	}

	user := models.User{
		UserID: uuid.New(),
		Name:   body.Name,
		Email:  body.Email,
	}

	existingUser, err:=queries.GetUserByEmail(r.Context(),user)

	if err == nil {
		utils.RespondWithError(
			w,
			fmt.Errorf("user with email %s already exists",existingUser),
			http.StatusConflict,
		)
		return
	}

	if err != pgx.ErrNoRows {
		utils.RespondWithError(
			w,
			err,
			http.StatusInternalServerError,
		)
		return
	}

	user.Token=utils.GenerateToken(user.UserID)

	user, err = queries.CreateUser(r.Context(), user)
	if err != nil {
		utils.RespondWithError(w, err, http.StatusInternalServerError)
		return
	}
	limiter.UpdateUserToken(user.UserID.String(),limiter.MAX_TOKENS)
	utils.RespondWithJson(w, http.StatusCreated, user)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	userId:=r.Context().Value("userId").(uuid.UUID)
	user, err := queries.GetUserByID(r.Context(), userId)
	if err != nil {
	utils.RespondWithError(w, err, http.StatusInternalServerError)
	return
	}
	fmt.Println("returnning user",user)
	utils.RespondWithJson(w, http.StatusCreated, user) 
}
