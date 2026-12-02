package addon

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/feature/integration"
	"github.com/sbondCo/Watcharr/media/tmdb"
	"github.com/sbondCo/Watcharr/util"
	"gorm.io/gorm"
)

type WatchedService interface {
	AddWatched(userId uint, ar domain.WatchedAddRequest, extraProps domain.WatchedAddExtraProps) (entity.Watched, error)
	UpdateWatched(userId uint, id uint, ar domain.WatchedUpdateRequest) (domain.WatchedUpdateResponse, error)
	GetWatchedItemById(userId uint, id uint) (entity.Watched, error)
}

type EpisodeService interface {
	SetWatchedEpisode(userId uint, ar domain.WatchedEpisodeSetRequest) (domain.WatchedEpisodeSetResponse, error)
}

type Service struct {
	db             *gorm.DB
	cfg            *config.ServerConfig
	tmdb           *tmdb.TMDB
	watchedService WatchedService
	episodeService EpisodeService
	authService    *integration.Service
}

func NewService(
	db *gorm.DB,
	cfg *config.ServerConfig,
	tmdb *tmdb.TMDB,
	watchedService WatchedService,
	episodeService EpisodeService,
	authService *integration.Service,
) *Service {
	return &Service{
		db:             db,
		cfg:            cfg,
		tmdb:           tmdb,
		watchedService: watchedService,
		episodeService: episodeService,
		authService:    authService,
	}
}

func (s *Service) Authenticate(token string) (uint, error) {
	return s.authService.Authenticate(token)
}

func (s *Service) GetManifest() ManifestResponse {
	stdExtra := []Extra{
		{Name: "skip"},
		{Name: "genre"},
		{Name: "search"},
	}
	stdSupported := []string{"skip", "genre", "search"}
	commonGenres := []string{
		"Action", "Adventure", "Animation", "Comedy", "Crime",
		"Documentary", "Drama", "Fantasy", "Horror", "Mystery",
		"Romance", "Science Fiction", "Thriller",
	}

	return ManifestResponse{
		ID:          "com.watcharr.nuvio.addon",
		Name:        "Watcharr",
		Version:     "1.3.0",
		Description: "Access your Watcharr personal library, watching series, planned movies, and scrobble progress on Android TV (NuvioTV & Stremio).",
		Logo:        "https://raw.githubusercontent.com/sbondCo/Watcharr/main/docs/static/img/watcharr_logo.png",
		Background:  "https://raw.githubusercontent.com/sbondCo/Watcharr/main/docs/static/img/preview.png",
		Resources:   []string{"catalog", "meta"},
		Types:       []string{"movie", "series"},
		IDPrefixes:  []string{"tmdb:", "tmdb", "tt"},
		BehaviorHints: &BehaviorHints{
			Configurable:          false,
			ConfigurationRequired: false,
		},
		Catalogs: []CatalogDescriptor{
			{
				Type:           "series",
				ID:             "watcharr_up_next_series",
				Name:           "Watcharr: Up Next",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
			{
				Type:           "series",
				ID:             "watcharr_watching_series",
				Name:           "Watcharr: Watching Series",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
			{
				Type:           "movie",
				ID:             "watcharr_watching_movies",
				Name:           "Watcharr: Watching Movies",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
			{
				Type:           "series",
				ID:             "watcharr_planned_series",
				Name:           "Watcharr: Planned Series",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
			{
				Type:           "movie",
				ID:             "watcharr_planned_movies",
				Name:           "Watcharr: Planned Movies",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
			{
				Type:           "series",
				ID:             "watcharr_finished_series",
				Name:           "Watcharr: Finished Series",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
			{
				Type:           "movie",
				ID:             "watcharr_finished_movies",
				Name:           "Watcharr: Finished Movies",
				Extra:          stdExtra,
				ExtraSupported: stdSupported,
				Genres:         commonGenres,
			},
		},
	}
}

type CatalogOptions struct {
	Skip   int
	Genre  string
	Search string
}

func (s *Service) GetCatalog(userId uint, mediaType string, catalogId string, opts CatalogOptions) (CatalogResponse, error) {
	var status entity.WatchedStatus
	var targetContentType entity.ContentType

	if mediaType == "movie" {
		targetContentType = entity.MOVIE
	} else if mediaType == "series" || mediaType == "tv" || mediaType == "show" {
		targetContentType = entity.SHOW
	} else {
		return CatalogResponse{}, errors.New("unsupported type")
	}

	switch catalogId {
	case "watcharr_up_next_series", "watcharr_watching_series", "watcharr_watching_movies":
		status = entity.WATCHING
	case "watcharr_planned_series", "watcharr_planned_movies":
		status = entity.PLANNED
	case "watcharr_finished_series", "watcharr_finished_movies":
		status = entity.FINISHED
	default:
		return CatalogResponse{}, fmt.Errorf("unknown catalog id: %s", catalogId)
	}

	var items []entity.Watched
	query := s.db.Model(&entity.Watched{}).
		Preload("Content").
		Preload("WatchedEpisodes").
		Joins("JOIN contents ON contents.id = watcheds.content_id").
		Where("watcheds.user_id = ? AND watcheds.status = ? AND contents.type = ?", userId, status, targetContentType)

	if opts.Genre != "" {
		query = query.Where("LOWER(contents.genres) LIKE ?", "%"+strings.ToLower(opts.Genre)+"%")
	}
	if opts.Search != "" {
		query = query.Where("LOWER(contents.title) LIKE ?", "%"+strings.ToLower(opts.Search)+"%")
	}

	if catalogId == "watcharr_up_next_series" {
		query = query.Order("COALESCE((SELECT MAX(we.updated_at) FROM watched_episodes we WHERE we.watched_id = watcheds.id), watcheds.updated_at) DESC")
	} else {
		query = query.Order("watcheds.updated_at DESC")
	}
	if opts.Skip > 0 {
		query = query.Offset(opts.Skip)
	}

	err := query.Limit(50).Find(&items).Error
	if err != nil {
		return CatalogResponse{}, err
	}

	metas := make([]MetaPreview, 0, len(items))
	for _, item := range items {
		if item.Content == nil {
			continue
		}

		c := item.Content
		poster := integration.BuildPosterURL(c.PosterPath)
		backdrop := integration.BuildPosterURL(c.BackdropPath)

		var relYear string
		if c.ReleaseDate != nil {
			relYear = strconv.Itoa(c.ReleaseDate.Year())
		}

		var genres []string
		if c.Genres != "" {
			for _, g := range strings.Split(c.Genres, ",") {
				g = strings.TrimSpace(g)
				if g != "" {
					genres = append(genres, g)
				}
			}
		}

		stremioId := fmt.Sprintf("tmdb:%d", c.TmdbID)
		if c.ImdbID != "" {
			stremioId = c.ImdbID
		}

		// Build progress & rating badge for Android TV preview
		var badgeParts []string
		if item.Rating > 0 {
			badgeParts = append(badgeParts, fmt.Sprintf("★ %.1f/10", item.Rating))
		} else if c.VoteAverage > 0 {
			badgeParts = append(badgeParts, fmt.Sprintf("★ %.1f", c.VoteAverage))
		}
		if c.Type == entity.SHOW {
			nextS, nextE := computeNextEpisodeLabel(item.WatchedEpisodes)
			if nextS > 0 && nextE > 0 {
				badgeParts = append(badgeParts, fmt.Sprintf("Up Next: S%02dE%02d", nextS, nextE))
			}
		}
		desc := c.Overview
		if len(badgeParts) > 0 {
			prefix := "[" + strings.Join(badgeParts, " • ") + "]"
			if desc != "" {
				desc = prefix + " " + desc
			} else {
				desc = prefix
			}
		}

		metas = append(metas, MetaPreview{
			ID:          stremioId,
			Type:        mediaType,
			Name:        c.Title,
			Poster:      poster,
			PosterShape: "poster",
			Background:  backdrop,
			Description: desc,
			ReleaseInfo: relYear,
			ImdbRating:  fmt.Sprintf("%.1f", c.VoteAverage),
			Genres:      genres,
		})
	}

	return CatalogResponse{Metas: metas}, nil
}

func computeNextEpisodeLabel(eps []entity.WatchedEpisode) (int, int) {
	maxS, maxE := 1, 0
	for _, ep := range eps {
		if ep.Status != entity.FINISHED {
			continue
		}
		if ep.SeasonNumber > maxS || (ep.SeasonNumber == maxS && ep.EpisodeNumber > maxE) {
			maxS = ep.SeasonNumber
			maxE = ep.EpisodeNumber
		}
	}
	return maxS, maxE + 1
}

func (s *Service) GetMeta(userId uint, mediaType string, id string) (MetaDetailResponse, error) {
	var tmdbId int
	var imdbId string

	if strings.HasPrefix(id, "tmdb:") {
		parsed, _ := strconv.Atoi(strings.TrimPrefix(id, "tmdb:"))
		tmdbId = parsed
	} else if strings.HasPrefix(id, "tt") {
		imdbId = id
	}

	var content entity.Content
	query := s.db.Model(&entity.Content{})
	if tmdbId > 0 {
		query = query.Where("tmdb_id = ?", tmdbId)
	} else if imdbId != "" {
		query = query.Where("imdb_id = ?", imdbId)
	} else {
		return MetaDetailResponse{}, errors.New("invalid id format")
	}

	err := query.First(&content).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) && s.tmdb != nil && tmdbId > 0 {
			if mediaType == "movie" {
				if m, mErr := s.tmdb.MovieDetails(tmdb.MovieDetailsOptions{ID: strconv.Itoa(tmdbId)}); mErr == nil {
					content.TmdbID = m.ID
					content.Title = m.Title
					content.Overview = m.Overview
					content.PosterPath = m.PosterPath
					content.BackdropPath = m.BackdropPath
					content.VoteAverage = m.VoteAverage
					content.Runtime = uint32(m.Runtime)
					content.Type = entity.MOVIE
					err = nil
				}
			} else {
				if sh, shErr := s.tmdb.ShowDetails(tmdb.ShowDetailsOptions{ID: strconv.Itoa(tmdbId)}); shErr == nil {
					content.TmdbID = sh.ID
					content.Title = sh.Name
					content.Overview = sh.Overview
					content.PosterPath = sh.PosterPath
					content.BackdropPath = sh.BackdropPath
					content.VoteAverage = sh.VoteAverage
					content.NumberOfSeasons = uint32(sh.NumberOfSeasons)
					content.Type = entity.SHOW
					err = nil
				}
			}
		}
		if err != nil {
			return MetaDetailResponse{}, err
		}
	}

	poster := integration.BuildPosterURL(content.PosterPath)
	backdrop := integration.BuildPosterURL(content.BackdropPath)
	var relYear string
	if content.ReleaseDate != nil {
		relYear = strconv.Itoa(content.ReleaseDate.Year())
	}

	var genres []string
	if content.Genres != "" {
		for _, g := range strings.Split(content.Genres, ",") {
			g = strings.TrimSpace(g)
			if g != "" {
				genres = append(genres, g)
			}
		}
	}

	var runtimeStr string
	if content.Runtime > 0 {
		runtimeStr = fmt.Sprintf("%d min", content.Runtime)
	}

	stremioId := id
	meta := MetaDetail{
		ID:          stremioId,
		Type:        mediaType,
		Name:        content.Title,
		Genres:      genres,
		Poster:      poster,
		Background:  backdrop,
		Description: content.Overview,
		ReleaseInfo: relYear,
		Runtime:     runtimeStr,
		ImdbRating:  fmt.Sprintf("%.1f", content.VoteAverage),
	}

	// If series, populate real episode entries from TMDB (with graceful fallback)
	if (mediaType == "series" || mediaType == "tv" || mediaType == "show") && content.Type == entity.SHOW {
		meta.Videos = s.buildSeriesVideos(stremioId, content.TmdbID, int(content.NumberOfSeasons))
	}

	return MetaDetailResponse{Meta: meta}, nil
}

func (s *Service) buildSeriesVideos(stremioId string, tmdbId int, numSeasons int) []Video {
	if numSeasons <= 0 {
		numSeasons = 1
	}
	if numSeasons > 50 {
		numSeasons = 50
	}

	var videos []Video
	if s.tmdb != nil && tmdbId > 0 {
		tmdbIdStr := strconv.Itoa(tmdbId)
		for sNum := 1; sNum <= numSeasons; sNum++ {
			sd, err := s.tmdb.SeasonDetails(tmdbIdStr, strconv.Itoa(sNum))
			if err != nil || len(sd.Episodes) == 0 {
				continue
			}
			for _, ep := range sd.Episodes {
				released := ""
				if ep.AirDate != "" {
					released = ep.AirDate + "T00:00:00.000Z"
				}
				thumb := ""
				if ep.StillPath != "" {
					thumb = "https://image.tmdb.org/t/p/w500" + ep.StillPath
				}
				videos = append(videos, Video{
					ID:        fmt.Sprintf("%s:%d:%d", stremioId, ep.SeasonNumber, ep.EpisodeNumber),
					Title:     ep.Name,
					Season:    ep.SeasonNumber,
					Episode:   ep.EpisodeNumber,
					Released:  released,
					Thumbnail: thumb,
					Overview:  ep.Overview,
				})
			}
		}
	}

	if len(videos) == 0 {
		for sNum := 1; sNum <= numSeasons; sNum++ {
			for epNum := 1; epNum <= 24; epNum++ {
				videos = append(videos, Video{
					ID:      fmt.Sprintf("%s:%d:%d", stremioId, sNum, epNum),
					Title:   fmt.Sprintf("Episode %d", epNum),
					Season:  sNum,
					Episode: epNum,
				})
			}
		}
	}
	return videos
}

func (s *Service) HandleScrobble(userId uint, p ScrobblePayload) error {
	slog.Info("Addon Scrobble received",
		"userId", userId,
		"event", p.Event,
		"mediaType", p.MediaType,
		"tmdbId", p.TmdbID,
		"season", p.SeasonNumber,
		"episode", p.EpisodeNumber,
		"progress", p.Progress)

	isStartOrInProgress := p.Event == "start" || (p.Progress >= 5.0 && p.Progress < 80.0)
	isCompleted := p.Progress >= 80.0

	if !isStartOrInProgress && !isCompleted {
		slog.Debug("Addon Scrobble: Progress too low, ignoring", "progress", p.Progress)
		return nil
	}

	// 1. Resolve content
	var content entity.Content
	query := s.db.Model(&entity.Content{})
	if p.TmdbID > 0 {
		query = query.Where("tmdb_id = ?", p.TmdbID)
	} else if p.ImdbID != "" {
		query = query.Where("imdb_id = ?", p.ImdbID)
	} else {
		return errors.New("scrobble missing tmdbId and imdbId")
	}

	var watched entity.Watched
	contentErr := query.First(&content).Error
	if contentErr != nil {
		if errors.Is(contentErr, gorm.ErrRecordNotFound) && p.TmdbID > 0 {
			supportedMedia := util.SupportedMediaMovie
			initialStatus := entity.WATCHING
			if p.MediaType == "series" || p.MediaType == "tv" {
				supportedMedia = util.SupportedMediaShow
			} else if isCompleted {
				initialStatus = entity.FINISHED
			}
			created, addErr := s.watchedService.AddWatched(userId, domain.WatchedAddRequest{
				Status:      initialStatus,
				ContentType: supportedMedia,
				TMDBID:      p.TmdbID,
			}, domain.WatchedAddExtraProps{})
			if addErr != nil {
				return addErr
			}
			watched = created
			if err := s.db.Model(&entity.Content{}).Where("id = ?", watched.ContentID).First(&content).Error; err != nil {
				return nil
			}
		} else {
			return contentErr
		}
	} else {
		// 2. Find existing watched record for user
		err := s.db.Model(&entity.Watched{}).
			Where("user_id = ? AND content_id = ?", userId, content.ID).
			First(&watched).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			supportedMedia := util.SupportedMediaMovie
			initialStatus := entity.WATCHING
			if content.Type == entity.SHOW {
				supportedMedia = util.SupportedMediaShow
			} else if isCompleted {
				initialStatus = entity.FINISHED
			}

			createdWatched, addErr := s.watchedService.AddWatched(userId, domain.WatchedAddRequest{
				Status:      initialStatus,
				ContentType: supportedMedia,
				TMDBID:      content.TmdbID,
			}, domain.WatchedAddExtraProps{})
			if addErr != nil {
				return addErr
			}
			watched = createdWatched
		} else if err != nil {
			return err
		}
	}

	// If playback just started / in progress (<80%), ensure PLANNED items move to WATCHING
	if !isCompleted {
		if watched.Status == entity.PLANNED {
			_, upErr := s.watchedService.UpdateWatched(userId, watched.ID, domain.WatchedUpdateRequest{
				Status: entity.WATCHING,
			})
			return upErr
		}
		return nil
	}

	// 3. Mark Movie as Finished
	if content.Type == entity.MOVIE {
		_, upErr := s.watchedService.UpdateWatched(userId, watched.ID, domain.WatchedUpdateRequest{
			Status: entity.FINISHED,
		})
		return upErr
	}

	// 4. Mark Episode as Finished for TV Show
	if content.Type == entity.SHOW && p.SeasonNumber > 0 && p.EpisodeNumber > 0 {
		now := time.Now()
		_, epErr := s.episodeService.SetWatchedEpisode(userId, domain.WatchedEpisodeSetRequest{
			WatchedID:     watched.ID,
			SeasonNumber:  p.SeasonNumber,
			EpisodeNumber: p.EpisodeNumber,
			Status:        entity.FINISHED,
		})
		if epErr != nil {
			slog.Error("Failed to set watched episode from scrobble", "error", epErr)
			return epErr
		}

		// Keep series in WATCHING status and update timestamp
		_ = s.db.Model(&entity.Watched{}).
			Where("id = ?", watched.ID).
			Updates(map[string]any{
				"status":     entity.WATCHING,
				"updated_at": now,
			}).Error
	}

	return nil
}
