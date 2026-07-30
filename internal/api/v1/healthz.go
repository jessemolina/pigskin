package v1

import (
	"context"

	connectrpc "connectrpc.com/connect"

	pb "github.com/jessemolina/pigskin/pkg/pigskinv1"
	"github.com/jessemolina/pigskin/pkg/pigskinv1/pigskinv1connect"
)

// HealthHandler implements pigskinv1connect.HealthServiceHandler —
// liveness signal only, does not touch dependencies.
type HealthHandler struct {
	pigskinv1connect.UnimplementedHealthServiceHandler
}

func newHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// CheckHealth returns a static payload identifying the API version.
// Presence of a response is the signal — the fields are advisory.
func (h *HealthHandler) CheckHealth(
	_ context.Context,
	_ *connectrpc.Request[pb.CheckHealthRequest],
) (*connectrpc.Response[pb.CheckHealthResponse], error) {
	return connectrpc.NewResponse(&pb.CheckHealthResponse{
		Status:  "ok",
		Version: "v1",
	}), nil
}
