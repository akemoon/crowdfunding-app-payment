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

const userIDHeader = "X-User-ID"

func Contribute(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := httplib.ParseUUIDHeader(r, userIDHeader)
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

func GetPayout(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := httplib.ParseUUIDHeader(r, userIDHeader)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		projectID, err := uuid.Parse(r.PathValue("projectID"))
		if err != nil {
			http.Error(w, "invalid project id", http.StatusBadRequest)
			return
		}

		payout, err := svc.GetPayout(r.Context(), userID, projectID)
		if err != nil {
			log.Printf("GetPayout: %v", err)
			status, resp := httplib.MapErrToHTTP(err, GetPayoutMapRules)
			httplib.WriteJSON(w, status, resp)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, payout)
	}
}

// TODO: implement GET /contributions/export?projectID={id} — export project contributions as CSV
// for the project author. Requires X-User-ID header; verify ownership via project service before
// returning data. Use encoding/csv from stdlib. Return Content-Disposition: attachment; filename="contributions.csv".
// Columns: id, project_id, amount, created_at.

// TODO: implement GET /stats/project/{id}/timeline — time-series contribution stats for
// building donation charts. Should accept query params: from, to (RFC3339), interval (day|week|month).
// SQL: SELECT date_trunc($interval, created_at) as period, SUM(amount), COUNT(*) FROM contributions
// WHERE project_id = $1 AND created_at BETWEEN $2 AND $3 GROUP BY period ORDER BY period.

func GetProjectStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := httplib.ParseUUIDHeader(r, userIDHeader)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		projectID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid project id", http.StatusBadRequest)
			return
		}

		stats, err := svc.GetProjectStats(r.Context(), userID, projectID)
		if err != nil {
			log.Printf("GetProjectStats: %v", err)
			status, resp := httplib.MapErrToHTTP(err, GetProjectStatsMapRules)
			httplib.WriteJSON(w, status, resp)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, stats)
	}
}

func GetUserStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		userID, err := httplib.ParseUUIDHeader(r, userIDHeader)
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
