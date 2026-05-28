package routes

import (
	"context"
	"net/http"
	"time"
	"voting-system/controllers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	h := controllers.NewHandler(db)
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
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

	// Endpoint untuk kandidat
	r.GET("/candidates", h.GetCandidates)               // Lihat semua kandidat
	r.GET("/candidates/:id", h.GetCandidateByID)        // Lihat kandidat yang ada berdasarkan ID
	r.GET("/candidates/ranking", h.GetCandidateRanking) // Update Ranking
	r.POST("/candidates", h.CreateCandidate)            // Tambah kandidat baru
	r.DELETE("/candidates/:id", h.DeleteCandidate)      // Hapus kandidat
	r.POST("/vote", h.Vote)                             // Voting utama via voter
	r.GET("/voters", h.GetVoters)                       // Lihat semua voter
	r.POST("/voters", h.CreateVoter)                    // Tambah voter baru

	return r
}
