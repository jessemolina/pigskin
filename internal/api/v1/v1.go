package v1

import (
	"log/slog"
	"net/http"

	connectrpc "connectrpc.com/connect"

	"github.com/mentaurolabs/go-web/connect"

	"github.com/jessemolina/pigskin/internal/biz"
	"github.com/jessemolina/pigskin/pkg/pigskinv1/pigskinv1connect"
)

// Api composes pigskin's v1 Connect handlers into a single
// [connect.Service] mounted at "/". Handler URLs are Connect-native
// (POST /pigskin.v1.{Service}/{Method}) — no REST transcoding.
//
// Composition mirrors ../service-cookbook/internal/api/v1/v1.go:
// one Api per API version; per-service handler files register with
// Api via builder methods.
type Api struct {
	registry  *biz.Registry
	log       *slog.Logger
	defSeason int
	defWeek   int
}

// NewApi constructs the v1 Api against the biz Registry and operator
// defaults for season/week.
func NewApi(registry *biz.Registry, log *slog.Logger, defSeason, defWeek int) *Api {
	return &Api{registry: registry, log: log, defSeason: defSeason, defWeek: defWeek}
}

// Service composes every registered Connect handler into a single
// [connect.Service] suitable for [connect.Server.Register].
func (a *Api) Service() connect.Service {
	mux := http.NewServeMux()
	opts := connectrpc.WithInterceptors(connect.NewInterceptors(a.log)...)

	healthPath, healthHandler := pigskinv1connect.NewHealthServiceHandler(newHealthHandler(), opts)
	mux.Handle(healthPath, healthHandler)

	leaguesPath, leaguesHandler := pigskinv1connect.NewLeaguesServiceHandler(
		newLeaguesHandler(a.registry, a.log, a.defSeason), opts,
	)
	mux.Handle(leaguesPath, leaguesHandler)

	boardsPath, boardsHandler := pigskinv1connect.NewBoardsServiceHandler(
		newBoardsHandler(a.registry, a.log, a.defSeason, a.defWeek), opts,
	)
	mux.Handle(boardsPath, boardsHandler)

	return connect.NewService("/", mux)
}
