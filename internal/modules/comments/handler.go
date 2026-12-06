package comments

import (
	"net/http"
	"strings"
	"time"

	"Rhythmic/internal/modules/auth"
	"Rhythmic/internal/storage"
	"Rhythmic/internal/storage/postgres"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup, repo *postgres.SocialRepo, authSvc *auth.Service) {
	rg.GET("/tracks/:id/comments", func(c *gin.Context) {
		items, err := repo.ListComments(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get comments"})
			return
		}
		c.JSON(http.StatusOK, views(items))
	})
	protected := rg.Group("/tracks/:id/comments")
	protected.Use(auth.RequireAuth(authSvc))
	protected.POST("", func(c *gin.Context) {
		var body struct {
			Text string `json:"text" binding:"required,min=1,max=2000"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		value, _ := c.Get("userID")
		userID, _ := value.(string)
		comment, err := repo.AddComment(userID, c.Param("id"), strings.TrimSpace(body.Text))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to add comment"})
			return
		}
		c.JSON(http.StatusCreated, view(comment))
	})
	rg.DELETE("/comments/:id", auth.RequireAuth(authSvc), func(c *gin.Context) {
		value, _ := c.Get("userID")
		userID, _ := value.(string)
		if err := repo.DeleteComment(c.Param("id"), userID); err != nil {
			if err == storage.ErrNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete comment"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}

func views(items []postgres.Comment) []gin.H {
	out := make([]gin.H, 0, len(items))
	for _, item := range items {
		out = append(out, view(item))
	}
	return out
}

func view(item postgres.Comment) gin.H {
	return gin.H{
		"id":         item.ID,
		"user_id":    item.UserID,
		"username":   item.Username,
		"track_id":   item.TrackID,
		"text":       item.Text,
		"created_at": item.CreatedAt.Format(time.RFC3339),
	}
}
