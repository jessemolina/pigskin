package admin

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	webrest "github.com/mentaurolabs/go-web/rest"

	"github.com/jessemolina/pigskin/internal/biz"
)

// NewService constructs a go-web/rest Service registering the admin
// route group under /admin. Wire via server.Register(admin.NewService(...)).
//
// Routes:
//   - POST /admin/sync          — full SyncService trigger (leagues + players + views), ADR-004
//   - POST /admin/sync/leagues  — leagues-only sync (fast iteration on scoring configs)
//   - GET  /admin/board.csv     — printable draftprep board
func NewService(syncSvc *biz.SyncService, reg *biz.Registry, log *slog.Logger, defSeason, defWeek int) webrest.Service {
	return webrest.NewService("/admin", func(g *gin.RouterGroup) {
		g.POST("/sync", NewSyncHandler(syncSvc, log, defSeason, defWeek))
		g.POST("/sync/leagues", NewSyncLeaguesHandler(syncSvc, log, defSeason))
		g.GET("/board.csv", NewBoardHandler(reg, log, defSeason, defWeek))
	})
}
