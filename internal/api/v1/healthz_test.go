package v1

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	connectrpc "connectrpc.com/connect"

	pb "github.com/jessemolina/pigskin/pkg/pigskinv1"
	"github.com/jessemolina/pigskin/pkg/pigskinv1/pigskinv1connect"
)

// TestHealthHandler_CheckHealth exercises the full Connect wire path —
// spins the handler behind httptest.Server, calls via a real Connect
// client. Proves end-to-end that the wire path is intact + response
// shape matches the contract.
func TestHealthHandler_CheckHealth(t *testing.T) {
	mux := http.NewServeMux()
	path, handler := pigskinv1connect.NewHealthServiceHandler(newHealthHandler())
	mux.Handle(path, handler)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := pigskinv1connect.NewHealthServiceClient(srv.Client(), srv.URL)
	resp, err := client.CheckHealth(context.Background(), connectrpc.NewRequest(&pb.CheckHealthRequest{}))
	if err != nil {
		t.Fatalf("CheckHealth: %v", err)
	}
	if resp.Msg.Status != "ok" {
		t.Errorf("status: got %q, want ok", resp.Msg.Status)
	}
	if resp.Msg.Version != "v1" {
		t.Errorf("version: got %q, want v1", resp.Msg.Version)
	}
}
