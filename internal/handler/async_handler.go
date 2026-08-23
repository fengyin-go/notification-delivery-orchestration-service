package handler

import (
	"context"
	"net/http"

	"notification/internal/delivery"
	"notification/pkg/httpx"
)

func (s *Server) startAsyncDispatch(w http.ResponseWriter, r *http.Request) {
	var message delivery.Message
	if err := httpx.Decode(r, &message); err != nil {
		httpx.BadRequest(w, err.Error())
		return
	}
	s.svc.StartAsyncDispatch(context.Background(), message)
	httpx.JSON(w, http.StatusAccepted, 0, "accepted", nil)
}
