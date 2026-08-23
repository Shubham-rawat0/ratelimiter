package main

import (
	"net/http"

	"github.com/Shubham-rawat0/ratelimiter/controllers"
)

type Handler struct {
	userController controllers.UserController
}

func NewHandler() *Handler {
	return &Handler{userController: controllers.NewUserController()}
}

func (h *Handler) registerRoutes(mux *http.ServeMux) {
	mux.Handle("POST /user", ipLimiter(http.HandlerFunc(h.userController.CreateUser)))
	mux.Handle("GET /user", Middleware(http.HandlerFunc(h.userController.GetUser)))
}
