package main

import (
	"net/http"

	"github.com/Shubham-rawat0/ratelimiter/controllers"
)

type Handler struct{

}

func Newhandler() *Handler{
	return &Handler{}
}

func (h *Handler) registerRoutes(mux *http.ServeMux){
	mux.HandleFunc("POST /user",ipLimiter(http.HandlerFunc(controllers.CreateUser)))
	mux.HandleFunc("GET /user",Middleware(http.HandlerFunc(controllers.GetUser)))
}
