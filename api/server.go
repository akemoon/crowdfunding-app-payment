package api

import (
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/api/handler"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	"github.com/akemoon/golib/httplib"
	"github.com/akemoon/golib/httplib/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	r *httplib.Router
}

func NewServer() *Server {
	return &Server{
		r: httplib.NewRouter().Use(
			middleware.BaseMetrics(),
		),
	}
}

func (s *Server) AddPaymentHandlers(svc *payment.Service) {
	s.r.HandleFunc("POST /payments/contribute", handler.Contribute(svc))
	s.r.HandleFunc("GET /payments/payouts/{projectID}", handler.GetPayout(svc))
	s.r.HandleFunc("GET /payments/stats/project/{id}", handler.GetProjectStats(svc))
	s.r.HandleFunc("GET /payments/stats/user/{id}", handler.GetUserStats(svc))
}

func (s *Server) AddMetrics() {
	s.r.Handle("/metrics", promhttp.Handler())
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.r.Handler())
}
