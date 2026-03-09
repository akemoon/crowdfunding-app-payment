package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/golib/httplib"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	"github.com/google/uuid"
)

// @Summary Create contribution
// @Description Creates a contribution from a user to a project.
// @Tags payment
// @Accept json
// @Produce json
// @Param X-User-ID header string true "User ID (UUID)"
// @Param payload body domain.ContributeReq true "Contribution payload"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} httplib.ErrResp "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {object} httplib.ErrResp "Not Found"
// @Failure 405 {string} string "Method Not Allowed"
// @Failure 500 {object} httplib.ErrResp "Internal Server Error"
// @Router /contribute [post]
func Contribute(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := httplib.ParseUUIDHeader(r, "X-User-ID")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var req domain.ContributeReq

		err = json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		err = svc.Contribute(r.Context(), userID, req)
		if err != nil {
			log.Printf("service: %v", err)
			status, resp := httplib.MapErrToHTTP(err, CreateContributionMapRules)
			httplib.WriteJSON(w, status, resp)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// TODO: refactor
// @Summary Get project stats
// @Description Returns aggregated contribution stats for a project.
// @Tags payment
// @Produce json
// @Param id path string true "Project ID (UUID)"
// @Success 200 {object} domain.ProjectStats
// @Failure 400 {string} string "Bad Request"
// @Failure 405 {string} string "Method Not Allowed"
// @Failure 500 {string} string "Internal Server Error"
// @Router /stats/project/{id} [get]
func GetProjectStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		projectID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid project id", http.StatusBadRequest)
			return
		}

		stats, err := svc.GetProjectStats(r.Context(), projectID)
		if err != nil {
			log.Printf("GetProjectStats: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, stats)
	}
}

// TODO: refactor
// @Summary Get user stats
// @Description Returns aggregated contribution stats for user from X-User-ID header.
// @Tags payment
// @Produce json
// @Param X-User-ID header string true "User ID (UUID)"
// @Success 200 {object} domain.UserStats
// @Failure 401 {string} string "Unauthorized"
// @Failure 405 {string} string "Method Not Allowed"
// @Failure 500 {string} string "Internal Server Error"
// @Router /stats/user/{id} [get]
func GetUserStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		userID, err := httplib.ParseUUIDHeader(r, "X-User-ID")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		stats, err := svc.GetUserStats(r.Context(), userID)
		if err != nil {
			log.Printf("GetUserStats: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, stats)
	}
}
