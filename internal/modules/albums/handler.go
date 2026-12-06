package albums

import (
	"errors"
	"net/http"
	"time"

	"Rhythmic/internal/middleware"
	"Rhythmic/internal/models"
	"Rhythmic/internal/modules/auth"
	"Rhythmic/internal/storage"

	"github.com/gin-gonic/gin"
)

type Service struct {
	albums storage.AlbumRepository
}

func NewService(albums storage.AlbumRepository) *Service {
	return &Service{albums: albums}
}

func RegisterRoutes(rg *gin.RouterGroup, svc *Service, authSvc *auth.Service) {
	g := rg.Group("/albums")
	g.GET("", func(c *gin.Context) { handleGetAllAlbums(c, svc) })
	g.GET("/artist/:artist_id", func(c *gin.Context) { handleGetAlbumsByArtist(c, svc) })
	g.GET("/:id", func(c *gin.Context) { handleGetAlbum(c, svc) })
	protected := rg.Group("/albums")
	protected.Use(auth.RequireAuth(authSvc), middleware.RequireArtistRole())
	protected.POST("", func(c *gin.Context) { handleCreateAlbum(c, svc) })
	protected.POST("/:id/tracks", func(c *gin.Context) { handleAddTrack(c, svc) })
	protected.PUT("/:id", func(c *gin.Context) { handleUpdateAlbum(c, svc) })
	protected.DELETE("/:id", func(c *gin.Context) { handleDeleteAlbum(c, svc) })
	protected.DELETE("/:id/tracks/:track_id", func(c *gin.Context) { handleRemoveTrack(c, svc) })
	library := rg.Group("/library/albums")
	library.Use(auth.RequireAuth(authSvc))
	library.GET("", func(c *gin.Context) { handleSavedAlbums(c, svc) })
	library.POST("", func(c *gin.Context) { handleSaveAlbum(c, svc) })
	library.DELETE("/:id", func(c *gin.Context) { handleUnsaveAlbum(c, svc) })
}

func handleSavedAlbums(c *gin.Context, svc *Service) {
	value, _ := c.Get("userID")
	userID, _ := value.(string)
	ids, err := svc.albums.SavedByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get saved albums"})
		return
	}
	if ids == nil {
		ids = []string{}
	}
	c.JSON(http.StatusOK, gin.H{"album_ids": ids})
}

func handleSaveAlbum(c *gin.Context, svc *Service) {
	var body struct {
		AlbumID string `json:"album_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "album_id is required"})
		return
	}
	value, _ := c.Get("userID")
	userID, _ := value.(string)
	if err := svc.albums.SaveForUser(userID, body.AlbumID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func handleUnsaveAlbum(c *gin.Context, svc *Service) {
	value, _ := c.Get("userID")
	userID, _ := value.(string)
	if err := svc.albums.UnsaveForUser(userID, c.Param("id")); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not saved"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove album"})
		return
	}
	c.Status(http.StatusNoContent)
}

func handleGetAllAlbums(c *gin.Context, svc *Service) {
	albums, err := svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get albums"})
		return
	}
	c.JSON(http.StatusOK, albums)
}

func handleGetAlbum(c *gin.Context, svc *Service) {
	album, err := svc.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get album"})
		return
	}
	c.JSON(http.StatusOK, album)
}

func handleGetAlbumsByArtist(c *gin.Context, svc *Service) {
	albums, err := svc.GetByArtistID(c.Param("artist_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get albums"})
		return
	}
	c.JSON(http.StatusOK, albums)
}

func handleCreateAlbum(c *gin.Context, svc *Service) {
	var req CreateAlbumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userValue, exists := c.Get("user")
	user, ok := userValue.(models.User)
	if !exists || !ok || user.Role != models.RoleArtist {
		c.JSON(http.StatusForbidden, gin.H{"error": "artist account required"})
		return
	}
	req.ArtistID = user.ID
	req.ArtistName = user.Username

	releaseDate, err := time.Parse(time.RFC3339, req.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid release_date format"})
		return
	}

	album, err := svc.Create(req, releaseDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create album"})
		return
	}
	c.JSON(http.StatusCreated, album)
}

func handleUpdateAlbum(c *gin.Context, svc *Service) {
	var req UpdateAlbumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	album, err := svc.Update(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update album"})
		return
	}
	c.JSON(http.StatusOK, album)
}

func handleDeleteAlbum(c *gin.Context, svc *Service) {
	err := svc.Delete(c.Param("id"))
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete album"})
		return
	}
	c.Status(http.StatusNoContent)
}

func handleAddTrack(c *gin.Context, svc *Service) {
	userValue, exists := c.Get("user")
	user, ok := userValue.(models.User)
	if !exists || !ok || user.Role != models.RoleArtist {
		c.JSON(http.StatusForbidden, gin.H{"error": "artist account required"})
		return
	}
	album, albumErr := svc.GetByID(c.Param("id"))
	if albumErr != nil {
		if errors.Is(albumErr, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get album"})
		return
	}
	if album.ArtistID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "only the album artist can add tracks"})
		return
	}
	var req AddTrackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := svc.AddTrack(c.Param("id"), req.TrackID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add track"})
		return
	}
	c.Status(http.StatusNoContent)
}

func handleRemoveTrack(c *gin.Context, svc *Service) {
	err := svc.RemoveTrack(c.Param("id"), c.Param("track_id"))
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "album not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove track"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Service) GetAll() ([]AlbumView, error) {
	albums, err := s.albums.GetAll()
	if err != nil {
		return nil, err
	}
	views := make([]AlbumView, len(albums))
	for i, album := range albums {
		views[i] = toView(album)
	}
	return views, nil
}

func (s *Service) GetByID(id string) (AlbumView, error) {
	album, err := s.albums.GetByID(id)
	if err != nil {
		return AlbumView{}, err
	}
	return toView(album), nil
}

func (s *Service) GetByArtistID(artistID string) ([]AlbumView, error) {
	albums, err := s.albums.GetByArtistID(artistID)
	if err != nil {
		return nil, err
	}
	views := make([]AlbumView, len(albums))
	for i, album := range albums {
		views[i] = toView(album)
	}
	return views, nil
}

func (s *Service) Create(req CreateAlbumRequest, releaseDate time.Time) (AlbumView, error) {
	album, err := s.albums.Create(models.Album{
		Title:       req.Title,
		ArtistID:    req.ArtistID,
		ArtistName:  req.ArtistName,
		CoverURL:    req.CoverURL,
		ReleaseDate: releaseDate,
		Genre:       req.Genre,
		TrackIDs:    req.TrackIDs,
	})
	if err != nil {
		return AlbumView{}, err
	}
	return toView(album), nil
}

func (s *Service) Update(id string, req UpdateAlbumRequest) (AlbumView, error) {
	existing, err := s.albums.GetByID(id)
	if err != nil {
		return AlbumView{}, err
	}

	updated := existing
	if req.Title != "" {
		updated.Title = req.Title
	}
	if req.CoverURL != "" {
		updated.CoverURL = req.CoverURL
	}
	if req.ReleaseDate != "" {
		releaseDate, err := time.Parse(time.RFC3339, req.ReleaseDate)
		if err == nil {
			updated.ReleaseDate = releaseDate
		}
	}
	if req.Genre != "" {
		updated.Genre = req.Genre
	}

	album, err := s.albums.Update(id, updated)
	if err != nil {
		return AlbumView{}, err
	}
	return toView(album), nil
}

func (s *Service) Delete(id string) error {
	return s.albums.Delete(id)
}

func (s *Service) AddTrack(albumID, trackID string) error {
	return s.albums.AddTrack(albumID, trackID)
}

func (s *Service) RemoveTrack(albumID, trackID string) error {
	return s.albums.RemoveTrack(albumID, trackID)
}

func toView(album models.Album) AlbumView {
	ids := album.TrackIDs
	if ids == nil {
		ids = []string{}
	}
	release := ""
	if !album.ReleaseDate.IsZero() {
		release = album.ReleaseDate.Format(time.RFC3339)
	}
	return AlbumView{
		ID:          album.ID,
		Title:       album.Title,
		ArtistID:    album.ArtistID,
		ArtistName:  album.ArtistName,
		CoverURL:    album.CoverURL,
		ReleaseDate: release,
		Genre:       album.Genre,
		TrackIDs:    ids,
		CreatedAt:   album.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   album.UpdatedAt.Format(time.RFC3339),
	}
}
