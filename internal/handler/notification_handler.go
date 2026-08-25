package handler

import (
	"net/http"

	"notification/internal/model"
	"notification/internal/service"
	"notification/pkg/httpx"
)

var dispatchRequestPool = make(chan *dispatchRequest, 1)
var dispatchRequestReleaseHook func()

func (s *Server) registerNotificationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/notifications/send", s.sendNotification)
	mux.HandleFunc("POST /api/notifications/send-subscribers", s.sendToSubscribers)
	mux.HandleFunc("GET /api/notifications", s.listNotifications)
	mux.HandleFunc("GET /api/notifications/stats", s.statsNotifications)
	mux.HandleFunc("GET /api/notifications/{id}", s.getNotification)
	mux.HandleFunc("POST /api/notifications/{id}/sent", s.markSent)
	mux.HandleFunc("POST /api/notifications/{id}/failed", s.markFailed)
	mux.HandleFunc("POST /api/notifications/{id}/retry", s.retryNotification)
	mux.HandleFunc("POST /api/deliveries", s.dispatchNotification)
	mux.HandleFunc("GET /api/deliveries/{id}", s.getDelivery)
}

type dispatchRequest struct {
	NotificationID string            `json:"notification_id"`
	UserID         string            `json:"user_id"`
	ChannelID      string            `json:"channel_id"`
	Payload        string            `json:"payload"`
	Metadata       map[string]string `json:"metadata"`
}

func (s *Server) dispatchNotification(w http.ResponseWriter, r *http.Request) {
	req := acquireDispatchRequest()
	defer releaseDispatchRequest(req)
	// 清空复用对象的所有字段：json.Decode 只覆盖请求体里出现的键，
	// 缺省字段会残留上一条请求的数据（典型如省略 metadata 时继承前一条值）。
	resetDispatchRequest(req)
	if err := httpx.Decode(r, req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	// 拷贝出本次请求独占的数据后再交给 service：Dispatch 会阻塞等待下游，
	// 若直接持有 req 的引用，下一条请求复用同一对象会把字段改写成别人的值。
	input := service.DispatchInput{
		NotificationID: req.NotificationID,
		UserID:         req.UserID,
		ChannelID:      req.ChannelID,
		Payload:        append([]byte(nil), req.Payload...),
		Metadata:       cloneStringMap(req.Metadata),
	}
	record, err := s.svc.Dispatch(r.Context(), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, record)
}

// resetDispatchRequest 把复用对象恢复到零值，避免上一条请求的残留字段污染本次解码。
func resetDispatchRequest(req *dispatchRequest) {
	req.NotificationID = ""
	req.UserID = ""
	req.ChannelID = ""
	req.Payload = ""
	req.Metadata = nil
}

// cloneStringMap 返回 map 的深拷贝；nil 输入返回 nil，保证调用方独占数据。
func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func acquireDispatchRequest() *dispatchRequest {
	select {
	case request := <-dispatchRequestPool:
		return request
	default:
		return &dispatchRequest{}
	}
}

func releaseDispatchRequest(request *dispatchRequest) {
	select {
	case dispatchRequestPool <- request:
	default:
	}
}

func (s *Server) getDelivery(w http.ResponseWriter, r *http.Request) {
	record, err := s.svc.GetDelivery(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, record)
}

type sendNotificationRequest struct {
	TemplateID string            `json:"template_id"`
	ChannelID  string            `json:"channel_id"`
	UserID     string            `json:"user_id"`
	Title      string            `json:"title"`
	Vars       map[string]string `json:"vars"`
}

func (s *Server) sendNotification(w http.ResponseWriter, r *http.Request) {
	var req sendNotificationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.SendNotification(service.SendInput{
		TemplateID: req.TemplateID,
		ChannelID:  req.ChannelID,
		UserID:     req.UserID,
		Title:      req.Title,
		Vars:       req.Vars,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, n)
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.NotificationFilter{
		UserID:    r.URL.Query().Get("user_id"),
		ChannelID: r.URL.Query().Get("channel_id"),
		Status:    r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListNotifications(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getNotification(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.GetNotification(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) markSent(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.MarkSent(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

type markFailedRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) markFailed(w http.ResponseWriter, r *http.Request) {
	var req markFailedRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.MarkFailed(r.PathValue("id"), req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) statsNotifications(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.StatsNotifications(r.URL.Query().Get("user_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

type sendToSubscribersRequest struct {
	TemplateID string            `json:"template_id"`
	ChannelID  string            `json:"channel_id"`
	Title      string            `json:"title"`
	Vars       map[string]string `json:"vars"`
}

func (s *Server) sendToSubscribers(w http.ResponseWriter, r *http.Request) {
	var req sendToSubscribersRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.SendToSubscribers(req.TemplateID, req.ChannelID, req.Title, req.Vars)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"sent": count})
}

func (s *Server) retryNotification(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.RetryNotification(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}
