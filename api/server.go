package api

import (
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/api/handler"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Server struct {
	r *http.ServeMux
}

func NewServer() *Server {
	return &Server{r: http.NewServeMux()}
}

func (s *Server) AddPaymentHandlers(svc *payment.Service) {
	s.r.HandleFunc("POST /contributions", handler.Contribute(svc))
	s.r.HandleFunc("GET /contributions/{id}", handler.GetContribution(svc))
	s.r.HandleFunc("GET /contributions", handler.ListContributions(svc))
	s.r.HandleFunc("GET /users/{id}/stats", handler.GetUserStats(svc))
	s.r.HandleFunc("GET /projects/{id}/stats", handler.GetProjectStats(svc))
}

func (s *Server) AddSwaggerUI() {
	s.r.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.r)
}
