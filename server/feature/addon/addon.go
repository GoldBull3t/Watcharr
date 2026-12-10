package addon

import (
	"errors"
	"log/slog"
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
