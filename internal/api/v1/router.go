package v1

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	webrest "github.com/mentaurolabs/go-web/rest"

	"github.com/jessemolina/pigskin/internal/biz"
)

// NewService constructs the v1 route group under /v1. Wire via
// server.Register(v1.NewService(...)).
//
// Routes:
//   - GET /v1/healthz         — liveness signal
//   - GET /v1/leagues         — list of leagues in the active season
//   - GET /v1/leagues/:id     — one league with settings inline
//   - GET /v1/boards/:scope   — JSON draft board for the given league scope
func NewService(reg *biz.Registry, log *slog.Logger, defSeason, defWeek int) webrest.Service {
	return webrest.NewService("/v1", func(g *gin.RouterGroup) {
		g.GET("/healthz", NewHealthzHandler())
		g.GET("/leagues", NewLeaguesListHandler(reg, log, defSeason))
		g.GET("/leagues/:id", NewLeagueGetHandler(reg, log))
		g.GET("/boards/:scope", NewBoardHandler(reg, log, defSeason, defWeek))
	})
}
