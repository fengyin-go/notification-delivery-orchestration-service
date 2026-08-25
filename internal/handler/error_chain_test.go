package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"notification/internal/config"
	"notification/internal/delivery"
	"notification/internal/model"
	"notification/internal/service"
	"notification/internal/store"
	"notification/pkg/logger"
)

type wrappedTemporaryTransport struct{ calls int }

func (t *wrappedTemporaryTransport) Send(context.Context, delivery.Message) error {
	t.calls++
	if t.calls == 1 {
		return fmt.Errorf("push adapter: %w", &delivery.TemporaryError{Err: errors.New("provider busy")})
	}
	return nil
}

func TestWrappedDeliveryErrorsKeepRetryAndHTTPMeaning(t *testing.T) {
	st := store.NewMemoryStore()
	transport := &wrappedTemporaryTransport{}
	svc := service.NewWithTransport(st, logger.New(), &config.Config{MaxRetry: 2}, transport)
	record, err := svc.Dispatch(context.Background(), service.DispatchInput{
		NotificationID: "notice-retry-1",
		UserID:         "user-31",
		ChannelID:      "push-backup",
		Payload:        []byte("provider retry"),
	})
	if err != nil {
		t.Errorf("wrapped temporary failure was returned: %v", err)
	}
	if transport.calls != 2 {
		t.Errorf("transport calls = %d, want 2", transport.calls)
	}
	if record == nil || record.Status != model.DeliveryDelivered || record.Attempt != 2 {
		t.Errorf("delivery after temporary failure = %#v, want delivered on attempt 2", record)
	}

	server := NewServer(svc, logger.New(), &config.Config{MaxRetry: 2})
	req := httptest.NewRequest(http.MethodPost, "/api/deliveries", bytes.NewBufferString(`{"user_id":"user-31","channel_id":"push-backup","payload":"missing notice id"}`))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.Routes().ServeHTTP(response, req)
	if response.Code != http.StatusBadRequest {
		t.Errorf("validation response status = %d, want 400; body=%s", response.Code, response.Body.String())
	}
}
