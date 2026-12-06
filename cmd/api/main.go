package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"Rhythmic/internal/config"
	"Rhythmic/internal/middleware"
	albumsModule "Rhythmic/internal/modules/albums"
	"Rhythmic/internal/modules/auth"
	commentsModule "Rhythmic/internal/modules/comments"
	followsModule "Rhythmic/internal/modules/follows"
	"Rhythmic/internal/modules/health"
	historyModule "Rhythmic/internal/modules/history"
	likesModule "Rhythmic/internal/modules/likes"
	playlistsModule "Rhythmic/internal/modules/playlists"
	"Rhythmic/internal/modules/recommendations"
	tracksModule "Rhythmic/internal/modules/tracks"
	"Rhythmic/internal/storage/memory"
	"Rhythmic/internal/storage/postgres"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, config.DatabaseURL())
	if err != nil {
		log.Fatal("database connection failed: ", err)
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		log.Fatal("database migration failed: ", err)
	}

	root := "."
	if _, err := os.Stat(filepath.Join(root, "public")); os.IsNotExist(err) {
		root = filepath.Join("..", "..")
	}
	if err := postgres.SeedDemo(ctx, pool, filepath.Join(root, "public", "music")); err != nil {
		log.Fatal("demo track seed failed: ", err)
	}

	addr := ":8090"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	publicURL := os.Getenv("PUBLIC_URL")
	if publicURL == "" {
		publicURL = "http://localhost" + addr
	}

	sessions := postgres.NewSessionRepo(pool)
	users := postgres.NewUserRepo(pool)
	trackStore := postgres.NewTrackRepo(pool, publicURL)
	playlistStore := postgres.NewPlaylistRepo(pool)
	albumStore := postgres.NewAlbumRepo(pool)
	artistStore := memory.NewArtistStore()
	followStore := postgres.NewFollowRepo(pool)
	likeStore := postgres.NewLikeRepo(pool)
	social := postgres.NewSocialRepo(pool)

	// Initialize services
	authSvc := auth.NewService(users, sessions)
	tracksSvc := tracksModule.NewService(trackStore)
	playlistsSvc := playlistsModule.NewService(playlistStore)
	albumsSvc := albumsModule.NewService(albumStore)
	followsSvc := followsModule.NewService(followStore, artistStore)
	likesSvc := likesModule.NewService(likeStore, trackStore)
	recommendationsSvc := recommendations.NewService(trackStore, followStore)
	healthSvc := health.NewService()

	// Setup router
	r := gin.Default()

	// Global middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Static("/uploads", filepath.Join(root, "public", "uploads"))

	// API routes
	api := r.Group("/api")
	health.RegisterRoutes(r, healthSvc)
	auth.RegisterRoutes(api, authSvc)
	auth.RegisterUserRoutes(api, authSvc)
	tracksModule.RegisterRoutes(api, tracksSvc, authSvc)
	playlistsModule.RegisterRoutes(api, playlistsSvc, authSvc)
	albumsModule.RegisterRoutes(api, albumsSvc, authSvc)
	followsModule.RegisterRoutes(api, followsSvc, authSvc)
	likesSvc.RegisterRoutes(api, authSvc)
	recommendations.RegisterRoutes(api, recommendationsSvc)
	commentsModule.RegisterRoutes(api, social, authSvc)
	historyModule.RegisterRoutes(api, social, authSvc)

	log.Println("api listening on", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
