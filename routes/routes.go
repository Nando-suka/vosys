package routes

import (
	"context"
	"log"
	"net/http"
	"time"
	"voting-system/config"
	"voting-system/controllers"
	"voting-system/middleware"
	"voting-system/repository"
	"voting-system/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	rl := middleware.NewRateLimiter(cfg.RateLimit, cfg.RateLimitWindow)
	r.Use(rl.Middleware())

	candidateRepo := repository.NewCandidateRepository(db)
	voterRepo := repository.NewVoterRepository(db)
	voteRepo := repository.NewVoteRepository(db)
	authRepo := repository.NewAuthRepository(db)

	h := controllers.NewHandler(
		service.NewCandidateService(candidateRepo),
		service.NewVoterService(voterRepo),
		service.NewVoteService(voteRepo),
	)

	authMW := middleware.NewAuthMiddleware(cfg.JWTSecret, cfg.AccessTokenExpiry)
	authService := service.NewAuthService(authRepo, authMW, cfg.RefreshTokenExpiry)
	if cfg.BootstrapAdmin {
		if err := authService.EnsureBootstrapAdmin(cfg.AdminEmail, cfg.AdminPassword); err != nil {
			log.Fatalf("failed to bootstrap admin user: %v", err)
		}
	}
	authHandler := controllers.NewAuthHandler(authService)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "error": "db_unavailable"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := sqlDB.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "error": "db_ping_failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	r.StaticFile("/", "./web/index.html")

	registerRoutes(r.Group("/api/v1"), h, authHandler, authMW, cfg)
	registerRoutes(r.Group(""), h, authHandler, authMW, cfg)

	return r
}

func registerRoutes(group *gin.RouterGroup, h *controllers.Handler, authHandler *controllers.AuthHandler, authMW *middleware.AuthMiddleware, cfg *config.Config) {
	group.POST("/auth/login", authHandler.Login)
	group.POST("/auth/refresh", authHandler.Refresh)

	group.GET("/candidates", h.GetCandidates)
	group.GET("/candidates/ranking", h.GetCandidateRanking)
	group.GET("/candidates/:id", h.GetCandidateByID)

	if cfg.AuthEnabled {
		admin := group.Group("")
		admin.Use(authMW.RequireAuth(), authMW.RequireRole(authMW.AdminRole))
		admin.POST("/candidates", h.CreateCandidate)
		admin.DELETE("/candidates/:id", h.DeleteCandidate)
	} else {
		group.POST("/candidates", h.CreateCandidate)
		group.DELETE("/candidates/:id", h.DeleteCandidate)
	}

	group.GET("/voters", h.GetVoters)
	group.POST("/voters", h.CreateVoter)
	group.POST("/vote", h.Vote)
}
