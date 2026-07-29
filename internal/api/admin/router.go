package admin

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	webrest "github.com/mentaurolabs/go-web/rest"

	"github.com/jessemolina/pigskin/internal/biz"
)

// NewService constructs a go-web/rest Service registering the admin
// route group under /admin. Wire via server.Register(admin.NewService(...)).
func NewService(svc *biz.SyncService, log *slog.Logger, defSeason, defWeek int) webrest.Service {
	return webrest.NewService("/admin", func(g *gin.RouterGroup) {
		g.POST("/sync", NewSyncHandler(svc, log, defSeason, defWeek))
	})
}
