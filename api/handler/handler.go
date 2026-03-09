package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	"github.com/google/uuid"
)

// @Summary Create contribution
// @Description Creates a contribution from a user to a project.
// @Tags payment
// @Accept json
// @Produce json
// @Param payload body domain.CreateContributionReq true "Contribution payload"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} ErrResp "Invalid request or business validation error"
// @Failure 405 {string} string "method not allowed"
// @Failure 500 {object} ErrResp "Internal error"
// @Router /contribute [post]
func Contribute(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req domain.CreateContributionReq

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		err = svc.Contribute(r.Context(), req)
		if err != nil {
			log.Printf("service: %s", err)

			status, resp := mapContributeErrToHTTP(err)
			writeJSON(w, status, resp)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// @Summary Get project stats
// @Description Returns aggregated contribution stats for a project.
// @Tags payment
// @Produce json
// @Param id path string true "Project ID (UUID)"
// @Success 200 {object} domain.ProjectStats
// @Failure 400 {string} string "invalid project id"
// @Failure 405 {string} string "method not allowed"
// @Failure 500 {string} string "internal error"
// @Router /stats/project/{id} [get]
func GetProjectStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		projectIDStr := r.PathValue("id")

		// TODO: check empty string
		projectID, err := uuid.Parse(projectIDStr)
		if err != nil {
			http.Error(w, "invalid project id", http.StatusBadRequest)
			return
		}

		stats, err := svc.GetProjectStats(r.Context(), projectID)
		if err != nil {
			log.Printf("service: %s", err)

			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, stats)
	}
}

// @Summary Get user stats
// @Description Returns aggregated contribution stats for user from X-User-ID header.
// @Tags payment
// @Produce json
// @Param X-User-ID header string true "User ID (UUID)"
// @Success 200 {object} domain.UserStats
// @Failure 401 {string} string "unauthorized"
// @Failure 405 {string} string "method not allowed"
// @Failure 500 {string} string "internal error"
// @Router /stats/user/{id} [get]
func GetUserStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		userIDStr := r.Header.Get("X-User-ID")
		if userIDStr == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		stats, err := svc.GetUserStats(r.Context(), userID)
		if err != nil {
			log.Printf("service: %s", err)

			http.Error(w, "internal error", http.StatusInternalServerError)
		}

		writeJSON(w, http.StatusOK, stats)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
