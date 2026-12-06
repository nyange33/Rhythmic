package tracks

type CreateTrackRequest struct {
	Title    string `json:"title" binding:"required,min=1,max=255"`
	Artist   string `json:"artist" binding:"required,min=1,max=255"`
	Album    string `json:"album" binding:"max=255"`
	Genre    string `json:"genre" binding:"max=100"`
	Duration int    `json:"duration" binding:"required,min=1"`
	AudioURL string `json:"audio_url" binding:"required,url,max=2048"`
	CoverURL string `json:"cover_url" binding:"omitempty,url,max=2048"`
	ArtistID string `json:"artist_id" binding:"required"`
}

type UpdateTrackRequest struct {
	Title    string `json:"title" binding:"omitempty,min=1,max=255"`
	Artist   string `json:"artist" binding:"omitempty,min=1,max=255"`
	Album    string `json:"album" binding:"omitempty,max=255"`
	Genre    string `json:"genre" binding:"omitempty,max=100"`
	Duration int    `json:"duration" binding:"omitempty,min=1"`
	AudioURL string `json:"audio_url" binding:"omitempty,url,max=2048"`
	CoverURL string `json:"cover_url" binding:"omitempty,url,max=2048"`
	ArtistID string `json:"artist_id" binding:"omitempty"`
}

type UploadAudioResponse struct {
	AudioURL string `json:"audio_url"`
	Duration int    `json:"duration"`
}

type TrackView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	Genre       string `json:"genre"`
	Duration    int    `json:"duration"`
	AudioURL    string `json:"audio_url"`
	CoverURL    string `json:"cover_url"`
	ArtistID    string `json:"artist_id"`
	ListenCount int    `json:"listen_count"`
	LikesCount  int    `json:"likes_count"`
	Hidden      bool   `json:"hidden"`
	CreatedAt   string `json:"created_at"`
}
