package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"notification/internal/config"
	"notification/internal/delivery"
	"notification/internal/model"
	"notification/internal/service"
	"notification/internal/store"
	"notification/pkg/logger"
)

type overlapTransport struct {
	mu      sync.Mutex
	calls   int
	blocked bool
	entered chan struct{}
	release chan struct{}
	first   delivery.Message
}

type metadataProbeTransport struct {
	entered chan struct{}
	release chan struct{}
	message delivery.Message
}

func (t *metadataProbeTransport) Send(_ context.Context, message delivery.Message) error {
	close(t.entered)
	<-t.release
	t.message = message
	return nil
}

func (t *overlapTransport) Send(_ context.Context, message delivery.Message) error {
	t.mu.Lock()
	t.calls++
	call := t.calls
	shouldBlock := !t.blocked && (string(message.Payload) == "alpha" ||
		(call == 2 && string(message.Payload) == "beta"))
	if shouldBlock {
		t.blocked = true
	}
	t.mu.Unlock()
	if shouldBlock {
		close(t.entered)
		<-t.release
		t.mu.Lock()
		t.first = message
		t.mu.Unlock()
	}
	return nil
}

func TestPooledDispatchRequestDoesNotCrossContaminateMetadata(t *testing.T) {
	st := store.NewMemoryStore()
	transport := &overlapTransport{entered: make(chan struct{}), release: make(chan struct{})}
	svc := service.NewWithTransport(st, logger.New(), &config.Config{MaxRetry: 1}, transport)
	server := httptest.NewServer(NewServer(svc, logger.New(), &config.Config{}).Routes())
	defer server.Close()
	defer func() { dispatchRequestReleaseHook = nil }()
	released := make(chan struct{})
	continueFirst := make(chan struct{})
	var hookCalls atomic.Int32
	dispatchRequestReleaseHook = func() {
		if hookCalls.Add(1) == 1 {
			close(released)
			<-continueFirst
		}
	}

	statusA := make(chan int, 1)
	go postPooledOwnershipDelivery(t, server.URL, `{"notification_id":"notice-pool-a","user_id":"user-a","channel_id":"push-main","payload":"alpha","metadata":{"tenant":"north","trace":"a"}}`, statusA)
	buggyPoolPath := false
	select {
	case <-released:
		buggyPoolPath = true
	case <-transport.entered:
	}
	statusB := make(chan int, 1)
	go postPooledOwnershipDelivery(t, server.URL, `{"notification_id":"notice-pool-b","user_id":"user-b","channel_id":"push-main","payload":"beta","metadata":{"tenant":"south","trace":"b"}}`, statusB)
	if got := <-statusB; got != http.StatusCreated {
		t.Errorf("second dispatch status = %d, want 201", got)
	}
	if buggyPoolPath {
		close(continueFirst)
		<-transport.entered
	}
	close(transport.release)
	if got := <-statusA; got != http.StatusCreated {
		t.Errorf("first dispatch status = %d, want 201", got)
	}

	transport.mu.Lock()
	first := transport.first
	transport.mu.Unlock()
	if got := first.Metadata["tenant"]; got != "north" {
		t.Errorf("first downstream tenant = %q, want north", got)
	}
	if string(first.Payload) != "alpha" {
		t.Errorf("first downstream payload = %q, want alpha", first.Payload)
	}
	for _, record := range st.ListDeliveries() {
		if record.NotificationID == "notice-pool-a" && record.Metadata["tenant"] != "north" {
			t.Errorf("stored first tenant = %q, want north", record.Metadata["tenant"])
		}
	}

	statusC := make(chan int, 1)
	go postPooledOwnershipDelivery(t, server.URL, `{"notification_id":"notice-pool-c","user_id":"user-c","channel_id":"push-main","payload":"gamma"}`, statusC)
	if got := <-statusC; got != http.StatusCreated {
		t.Errorf("third dispatch status = %d, want 201", got)
	}
	for _, record := range st.ListDeliveries() {
		if record.NotificationID == "notice-pool-c" && len(record.Metadata) != 0 {
			t.Errorf("third dispatch inherited metadata: %#v", record.Metadata)
		}
	}

	probe := &metadataProbeTransport{entered: make(chan struct{}), release: make(chan struct{})}
	directService := service.NewWithTransport(st, logger.New(), &config.Config{MaxRetry: 1}, probe)
	directMetadata := map[string]string{"tenant": "east"}
	directDone := make(chan struct{})
	var direct *model.Delivery
	var directErr error
	go func() {
		direct, directErr = directService.Dispatch(context.Background(), service.DispatchInput{
			NotificationID: "notice-direct", UserID: "user-d", ChannelID: "push-main",
			Payload: []byte("direct"), Metadata: directMetadata,
		})
		close(directDone)
	}()
	<-probe.entered
	directMetadata["tenant"] = "mutated-caller"
	close(probe.release)
	<-directDone
	if directErr != nil {
		t.Fatalf("direct dispatch: %v", directErr)
	}
	if direct.Metadata["tenant"] != "east" {
		t.Errorf("direct response metadata changed with caller map: %#v", direct.Metadata)
	}
	if probe.message.Metadata["tenant"] != "east" {
		t.Errorf("in-flight metadata changed with caller map: %#v", probe.message.Metadata)
	}
	loaded, err := st.GetDelivery(direct.ID)
	if err != nil {
		t.Fatalf("load direct delivery: %v", err)
	}
	loaded.Metadata["tenant"] = "mutated-reader"
	again, err := st.GetDelivery(direct.ID)
	if err != nil {
		t.Fatalf("reload direct delivery: %v", err)
	}
	if again.Metadata["tenant"] != "east" {
		t.Errorf("stored metadata escaped through query result: %#v", again.Metadata)
	}
}

func postPooledOwnershipDelivery(t *testing.T, baseURL, body string, status chan<- int) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, baseURL+"/api/deliveries", bytes.NewBufferString(body))
	if err != nil {
		t.Errorf("create delivery request: %v", err)
		status <- 0
		return
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Errorf("post delivery: %v", err)
		status <- 0
		return
	}
	defer response.Body.Close()
	status <- response.StatusCode
}
