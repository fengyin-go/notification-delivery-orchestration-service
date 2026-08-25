package handler

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"notification/internal/config"
	"notification/internal/model"
	"notification/internal/service"
	"notification/internal/store"
	"notification/pkg/logger"
)

type gatedNotificationStore struct {
	*store.MemoryStore
	ready sync.WaitGroup
	gate  chan struct{}
	once  sync.Once
}

func newGatedNotificationStore() *gatedNotificationStore {
	st := &gatedNotificationStore{MemoryStore: store.NewMemoryStore(), gate: make(chan struct{})}
	st.ready.Add(2)
	return st
}

func (s *gatedNotificationStore) GetNotification(id string) (*model.Notification, error) {
	record, err := s.MemoryStore.GetNotification(id)
	if err != nil {
		return nil, err
	}
	s.ready.Done()
	<-s.gate
	return record, nil
}

func TestConcurrentTerminalUpdatesStayAtomic(t *testing.T) {
	st := newGatedNotificationStore()
	now := time.Now()
	if err := st.CreateNotification(&model.Notification{
		ID: "notice-terminal-1", TemplateID: "template-1", ChannelID: "push-1",
		UserID: "user-44", Title: "release", Content: "ready", Status: model.NotificationPending,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("create notification: %v", err)
	}
	svc := service.New(st, logger.New(), &config.Config{MaxRetry: 2})
	server := httptest.NewServer(NewServer(svc, logger.New(), &config.Config{}).Routes())
	defer server.Close()

	statuses := make(chan int, 2)
	go postStatus(t, server.URL+"/api/notifications/notice-terminal-1/sent", "", statuses)
	go postStatus(t, server.URL+"/api/notifications/notice-terminal-1/failed", `{"reason":"provider rejected"}`, statuses)
	st.ready.Wait()
	st.once.Do(func() { close(st.gate) })

	got := []int{<-statuses, <-statuses}
	sort.Ints(got)
	if got[0] != http.StatusOK || got[1] != http.StatusConflict {
		t.Errorf("concurrent terminal response statuses = %v, want [200 409]", got)
	}
	stored, err := st.MemoryStore.GetNotification("notice-terminal-1")
	if err != nil {
		t.Fatalf("load final notification: %v", err)
	}
	if stored.Status != model.NotificationSent && stored.Status != model.NotificationFailed {
		t.Errorf("final notification status = %q, want one terminal status", stored.Status)
	}
}

func postStatus(t *testing.T, url, body string, statuses chan<- int) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Errorf("create request: %v", err)
		statuses <- 0
		return
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Errorf("post terminal status: %v", err)
		statuses <- 0
		return
	}
	defer response.Body.Close()
	statuses <- response.StatusCode
}
