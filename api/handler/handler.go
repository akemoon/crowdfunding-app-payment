package handler

import (
	"encoding/json"
	"net/http"

	"github.com/akemoon/crowdfunding-app-payment/domain"
	"github.com/akemoon/crowdfunding-app-payment/service/payment"
	"github.com/akemoon/golib/httplib"
	"github.com/google/uuid"
)

// Contribute godoc
// @Summary      Create a contribution
// @Tags         contributions
// @Accept       json
// @Produce      json
// @Param        body body domain.ContributeReq true "Contribution request"
// @Success      201  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /contributions [post]
func Contribute(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req domain.ContributeReq
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			httplib.WriteJSON(w, http.StatusBadRequest, httplib.ErrResp{Code: "bad_request", Message: "invalid body"})
			return
		}

		id, err := svc.Contribute(r.Context(), req)
		if err != nil {
			status, resp := httplib.MapErrToHTTP(err, CreateContributionRules)
			httplib.WriteJSON(w, status, resp)
			return
		}

		httplib.WriteJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
	}
}

// GetContribution godoc
// @Summary      Get contribution by ID
// @Tags         contributions
// @Produce      json
// @Param        id   path      string  true  "Contribution ID"
// @Success      200  {object}  domain.Contribution
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /contributions/{id} [get]
func GetContribution(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			httplib.WriteJSON(w, http.StatusBadRequest, httplib.ErrResp{Code: "bad_request", Message: "invalid id"})
			return
		}

		c, err := svc.GetContribution(r.Context(), id)
		if err != nil {
			status, resp := httplib.MapErrToHTTP(err, GetContributionRules)
			httplib.WriteJSON(w, status, resp)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, c)
	}
}

// ListContributions godoc
// @Summary      Get all contributions
// @Tags         contributions
// @Produce      json
// @Success      200  {array}   domain.Contribution
// @Failure      500  {object}  map[string]string
// @Router       /contributions [get]
func ListContributions(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := svc.ListContributions(r.Context())
		if err != nil {
			status, resp := httplib.MapErrToHTTP(err, nil)
			httplib.WriteJSON(w, status, resp)
			return
		}

		if items == nil {
			items = []domain.Contribution{}
		}

		httplib.WriteJSON(w, http.StatusOK, items)
	}
}

// GetUserStats godoc
// @Summary      Get user contribution stats
// @Tags         stats
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  domain.UserStats
// @Failure      500  {object}  map[string]string
// @Router       /users/{id}/stats [get]
func GetUserStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			httplib.WriteJSON(w, http.StatusBadRequest, httplib.ErrResp{Code: "bad_request", Message: "invalid id"})
			return
		}

		stats, err := svc.GetUserStats(r.Context(), id)
		if err != nil {
			status, resp := httplib.MapErrToHTTP(err, nil)
			httplib.WriteJSON(w, status, resp)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, stats)
	}
}

// GetProjectStats godoc
// @Summary      Get project contribution stats
// @Tags         stats
// @Produce      json
// @Param        id   path      string  true  "Project ID"
// @Success      200  {object}  domain.ProjectStats
// @Failure      500  {object}  map[string]string
// @Router       /projects/{id}/stats [get]
func GetProjectStats(svc *payment.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			httplib.WriteJSON(w, http.StatusBadRequest, httplib.ErrResp{Code: "bad_request", Message: "invalid id"})
			return
		}

		stats, err := svc.GetProjectStats(r.Context(), id)
		if err != nil {
			status, resp := httplib.MapErrToHTTP(err, nil)
			httplib.WriteJSON(w, status, resp)
			return
		}

		httplib.WriteJSON(w, http.StatusOK, stats)
	}
}
