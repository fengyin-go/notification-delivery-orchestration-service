package handler

import (
	"context"
	"net/http"

	"notification/internal/service"
	"notification/pkg/httpx"
)

type batchDispatchRequest struct {
	NotificationID string   `json:"notification_id"`
	ChannelID      string   `json:"channel_id"`
	Recipients     []string `json:"recipients"`
	Payload        string   `json:"payload"`
}

func (s *Server) dispatchBatch(w http.ResponseWriter, r *http.Request) {
	var request batchDispatchRequest
	if err := httpx.Decode(r, &request); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	summary, err := s.svc.DispatchBatch(context.Background(), service.BatchDispatchInput{
		NotificationID: request.NotificationID, ChannelID: request.ChannelID,
		Recipients: request.Recipients, Payload: []byte(request.Payload),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, summary)
}
