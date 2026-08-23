package handler

import (
	"net/http"

	"notification/internal/model"
	"notification/pkg/httpx"
)

func (s *Server) registerSubscriptionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/subscriptions", s.createSubscription)
	mux.HandleFunc("GET /api/subscriptions", s.listSubscriptions)
	mux.HandleFunc("GET /api/subscriptions/users", s.listSubscribedUsers)
	mux.HandleFunc("GET /api/subscriptions/channels", s.listUserChannels)
	mux.HandleFunc("PUT /api/subscriptions/{id}", s.updateSubscription)
	mux.HandleFunc("DELETE /api/subscriptions/{id}", s.deleteSubscription)
}

type createSubscriptionRequest struct {
	UserID    string `json:"user_id"`
	ChannelID string `json:"channel_id"`
}

func (s *Server) createSubscription(w http.ResponseWriter, r *http.Request) {
	var req createSubscriptionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sub, err := s.svc.CreateSubscription(req.UserID, req.ChannelID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sub)
}

func (s *Server) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SubscriptionFilter{
		UserID:    r.URL.Query().Get("user_id"),
		ChannelID: r.URL.Query().Get("channel_id"),
	}
	items, total, err := s.svc.ListSubscriptions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

type updateSubscriptionRequest struct {
	Enabled *bool `json:"enabled"`
}

func (s *Server) updateSubscription(w http.ResponseWriter, r *http.Request) {
	var req updateSubscriptionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sub, err := s.svc.UpdateSubscription(r.PathValue("id"), boolValue(req.Enabled))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sub)
}

func (s *Server) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteSubscription(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listSubscribedUsers(w http.ResponseWriter, r *http.Request) {
	ids, err := s.svc.SubscribedUserIDs(r.URL.Query().Get("channel_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ids)
}

func (s *Server) listUserChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := s.svc.ListUserChannels(r.URL.Query().Get("user_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, channels)
}
