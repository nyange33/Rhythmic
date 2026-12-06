package history

import (
	"net/http"
	"strconv"
	"time"

	"Rhythmic/internal/modules/auth"
	"Rhythmic/internal/storage/postgres"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup, repo *postgres.SocialRepo, authSvc *auth.Service) {
	g := rg.Group("/history")
	g.Use(auth.RequireAuth(authSvc))
	g.GET("", func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.Query("limit"))
		value, _ := c.Get("userID")
		userID, _ := value.(string)
		items, err := repo.ListHistory(userID, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get history"})
			return
		}
		out := make([]gin.H, 0, len(items))
		for _, item := range items {
			out = append(out, gin.H{"track_id": item.TrackID, "played_at": item.PlayedAt.Format(time.RFC3339)})
		}
		c.JSON(http.StatusOK, out)
	})
	g.POST("", func(c *gin.Context) {
		var body struct {
			TrackID string `json:"track_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		value, _ := c.Get("userID")
		userID, _ := value.(string)
		if err := repo.AddHistory(userID, body.TrackID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to save history"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
