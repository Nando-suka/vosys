package routes

import (
	"context"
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
	r.Use(middleware.Logger())

	rl := middleware.NewRateLimiter(cfg.RateLimit, cfg.RateLimitWindow)
	r.Use(rl.Middleware())

	candidateRepo := repository.NewCandidateRepository(db)
	voterRepo := repository.NewVoterRepository(db)
	voteRepo := repository.NewVoteRepository(db)

	h := controllers.NewHandler(
		service.NewCandidateService(candidateRepo),
		service.NewVoterService(voterRepo),
		service.NewVoteService(voteRepo),
	)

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

	api := r.Group("/api/v1")
	{
		api.GET("/candidates", h.GetCandidates)
		api.GET("/candidates/ranking", h.GetCandidateRanking)
		api.GET("/candidates/:id", h.GetCandidateByID)
		api.POST("/candidates", h.CreateCandidate)
		api.DELETE("/candidates/:id", h.DeleteCandidate)

		api.GET("/voters", h.GetVoters)
		api.POST("/voters", h.CreateVoter)
		api.POST("/vote", h.Vote)
	}

	// Backward-compatible routes for existing clients and demo page.
	r.GET("/candidates", h.GetCandidates)
	r.GET("/candidates/ranking", h.GetCandidateRanking)
	r.GET("/candidates/:id", h.GetCandidateByID)
	r.POST("/candidates", h.CreateCandidate)
	r.DELETE("/candidates/:id", h.DeleteCandidate)
	r.GET("/voters", h.GetVoters)
	r.POST("/voters", h.CreateVoter)
	r.POST("/vote", h.Vote)

	return r
}
