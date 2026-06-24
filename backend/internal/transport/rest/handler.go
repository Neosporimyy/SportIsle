package rest

import (
	"SGRS/internal/middleware"
	"SGRS/internal/service"
	v1 "SGRS/internal/transport/rest/v1"
	"SGRS/pkg/auth"
	"net/http"

	"github.com/gorilla/mux"
)

type Handler struct {
	services       *service.Services
	authMiddleware middleware.AuthMiddleware
	manager        auth.Manager
}

func NewHandler(services *service.Services, authMiddleware middleware.AuthMiddleware, manager auth.Manager) *Handler {
	return &Handler{
		services:       services,
		authMiddleware: authMiddleware,
		manager:        manager,
	}
}

func (h *Handler) Init() *mux.Router {
	router := mux.NewRouter()
	router.Use(panicRecovery)
	//middleware
	//swagger
	h.initAPI(router)
	return router
}

func (h *Handler) initAPI(router *mux.Router) {
	handlerV1 := v1.NewHandler(h.services, h.authMiddleware, h.manager)
	api := router.PathPrefix("/api").Subrouter()
	{
		handlerV1.Init(api)
	}
}

func panicRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
