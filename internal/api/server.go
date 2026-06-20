package api

import (
	"github.com/ZenHamza/chronos/internal/scheduler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
)

type Server struct {
	router *chi.Mux
	sched  *scheduler.Scheduler
	logger *zerolog.Logger
}

func New(sched *scheduler.Scheduler, logger *zerolog.Logger) *Server {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	}))

	s := &Server{router: r, sched: sched, logger: logger}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.router.Get("/health", s.handleHealth)
	s.router.Get("/api/jobs", s.handleListJobs)
	s.router.Post("/api/jobs", s.handleCreateJob)
	s.router.Delete("/api/jobs/{name}", s.handleDeleteJob)
}

func (s *Server) Start(port string) error {
	return nil // handled in main
}

func (s *Server) Handler() *chi.Mux {
	return s.router
}
