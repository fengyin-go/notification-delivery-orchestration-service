package service

import (
	"context"
	"testing"

	"notification/internal/config"
	"notification/internal/delivery"
	"notification/internal/store"
	"notification/pkg/logger"
)

type ownershipProbeTransport struct {
	entered chan struct{}
	release chan struct{}
	message delivery.Message
}

func (t *ownershipProbeTransport) Send(_ context.Context, message delivery.Message) error {
	close(t.entered)
	<-t.release
	t.message = message
	return nil
}

func TestDeliverySnapshotsRemainIsolatedAcrossRequests(t *testing.T) {
	probe := &ownershipProbeTransport{entered: make(chan struct{}), release: make(chan struct{})}
	probeService := NewWithTransport(store.NewMemoryStore(), logger.New(), &config.Config{MaxRetry: 1}, probe)
	probePayload := []byte("owned-before-send")
	probeMetadata := map[string]string{"tenant": "central"}
	probeDone := make(chan error, 1)
	go func() {
		_, err := probeService.Dispatch(context.Background(), DispatchInput{
			NotificationID: "notice-probe", UserID: "user-probe", ChannelID: "push-probe",
			Payload: probePayload, Metadata: probeMetadata,
		})
		probeDone <- err
	}()
	<-probe.entered
	probePayload[0] = 'X'
	probeMetadata["tenant"] = "changed-during-send"
	close(probe.release)
	if err := <-probeDone; err != nil {
		t.Fatalf("probe dispatch: %v", err)
	}
	if got := string(probe.message.Payload); got != "owned-before-send" {
		t.Errorf("in-flight payload followed caller mutation: %q", got)
	}
	if got := probe.message.Metadata["tenant"]; got != "central" {
		t.Errorf("in-flight metadata followed caller mutation: %q", got)
	}

	st := store.NewMemoryStore()
	transport := delivery.NewMemoryTransport()
	svc := NewWithTransport(st, logger.New(), &config.Config{MaxRetry: 1}, transport)
	payload := []byte("alpha-release")
	metadata := map[string]string{"tenant": "north", "trace": "trace-a"}

	record, err := svc.Dispatch(context.Background(), DispatchInput{
		NotificationID: "notice-owned-1",
		UserID:         "user-23",
		ChannelID:      "email-primary",
		Payload:        payload,
		Metadata:       metadata,
	})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	payload[0] = 'X'
	metadata["tenant"] = "south"
	if got := string(record.Payload); got != "alpha-release" {
		t.Errorf("returned payload changed with caller buffer: %q", got)
	}
	if got := record.Metadata["tenant"]; got != "north" {
		t.Errorf("returned metadata changed with caller map: %q", got)
	}

	record.Payload[1] = 'Y'
	record.Metadata["trace"] = "trace-returned"
	stored, err := st.GetDelivery(record.ID)
	if err != nil {
		t.Fatalf("get stored delivery: %v", err)
	}
	if got := string(stored.Payload); got != "alpha-release" {
		t.Errorf("stored payload changed with response object: %q", got)
	}
	if got := stored.Metadata["trace"]; got != "trace-a" {
		t.Errorf("stored metadata changed with response object: %q", got)
	}

	stored.Payload[2] = 'Z'
	stored.Metadata["tenant"] = "west"
	again, err := st.GetDelivery(record.ID)
	if err != nil {
		t.Fatalf("get stored delivery again: %v", err)
	}
	if got := string(again.Payload); got != "alpha-release" {
		t.Errorf("stored payload escaped through getter: %q", got)
	}
	if got := again.Metadata["tenant"]; got != "north" {
		t.Errorf("stored metadata escaped through getter: %q", got)
	}

	messages := transport.Messages()
	if len(messages) != 1 {
		t.Fatalf("transport messages = %d, want 1", len(messages))
	}
	messages[0].Payload[3] = 'Q'
	messages[0].Metadata["trace"] = "trace-reader"
	fresh := transport.Messages()[0]
	if got := string(fresh.Payload); got != "alpha-release" {
		t.Errorf("transport payload escaped through snapshot: %q", got)
	}
	if got := fresh.Metadata["trace"]; got != "trace-a" {
		t.Errorf("transport metadata escaped through snapshot: %q", got)
	}
}
