package api

import (
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/api/handler"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	"github.com/akemoon/golib/myhttp"
	"github.com/akemoon/golib/myhttp/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Server struct {
	r *myhttp.Router
}

func NewServer() *Server {
	return &Server{
		r: myhttp.NewRouter().Use(
			middleware.BaseMetrics(),
		),
	}
}

func (s *Server) AddPaymentHandlers(svc *payment.Service) {
	s.r.HandleFunc("POST /payment/contribute", handler.Contribute(svc))
	s.r.HandleFunc("GET /stats/project/{id}", handler.GetProjectStats(svc))
	s.r.HandleFunc("GET /stats/user/{id}", handler.GetUserStats(svc))
}

func (s *Server) AddMetrics() {
	s.r.Handle("/metrics", promhttp.Handler())
}

func (s *Server) AddSwaggerUI() {
	s.r.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.r.Handler())
}
