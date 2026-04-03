package http

import (
	"profile-service/delivery/http/handlers"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router         *gin.Engine
	profileHandler *handlers.ProfileHandler
}

func NewServer(profileHandler *handlers.ProfileHandler) *Server {
	router := gin.Default()

	return &Server{
		router:         router,
		profileHandler: profileHandler,
	}
}

func (s *Server) SetupRoutes() {
	s.router.GET("/profiles/:id", s.profileHandler.GetProfile)
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}
