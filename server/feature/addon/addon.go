package addon

import (
	"errors"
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

func isSeriesMediaType(mt string) bool {
	switch strings.ToLower(strings.TrimSpace(mt)) {
	case "series", "tv", "show", "episode":
		return true
	}
	return false
}

// normalizeScrobblePayload handles Stremio-style composite IDs such as
// "tt0944947:1:2" or "tmdb:1399:1:2" when sent inside ImdbID.
func normalizeScrobblePayload(p ScrobblePayload) ScrobblePayload {
	p.Event = strings.ToLower(strings.TrimSpace(p.Event))
	p.MediaType = strings.ToLower(strings.TrimSpace(p.MediaType))
	p.ImdbID = strings.TrimSpace(p.ImdbID)

	if strings.HasPrefix(p.ImdbID, "tmdb:") {
		parts := strings.Split(strings.TrimPrefix(p.ImdbID, "tmdb:"), ":")
		if len(parts) >= 1 && p.TmdbID == 0 {
			if id, err := strconv.Atoi(parts[0]); err == nil && id > 0 {
				p.TmdbID = id
			}
		}
		if len(parts) >= 3 && p.SeasonNumber == 0 && p.EpisodeNumber == 0 {
			if sNum, err := strconv.Atoi(parts[1]); err == nil && sNum > 0 {
				p.SeasonNumber = sNum
			}
			if eNum, err := strconv.Atoi(parts[2]); err == nil && eNum > 0 {
				p.EpisodeNumber = eNum
			}
		}
		p.ImdbID = ""
	} else if strings.HasPrefix(p.ImdbID, "tt") && strings.Contains(p.ImdbID, ":") {
		parts := strings.Split(p.ImdbID, ":")
		p.ImdbID = parts[0]
		if len(parts) >= 3 && p.SeasonNumber == 0 && p.EpisodeNumber == 0 {
			if sNum, err := strconv.Atoi(parts[1]); err == nil && sNum > 0 {
				p.SeasonNumber = sNum
			}
			if eNum, err := strconv.Atoi(parts[2]); err == nil && eNum > 0 {
				p.EpisodeNumber = eNum
			}
		}
	}

	if p.MediaType == "" && p.SeasonNumber > 0 && p.EpisodeNumber > 0 {
		p.MediaType = "series"
	}
	return p
}

// resolveTmdbIDFromImdb looks up a TMDB ID for an IMDb ID using TMDB's /find endpoint.
func (s *Service) resolveTmdbIDFromImdb(imdbId string, isShow bool) (int, bool) {
	if s.tmdb == nil || imdbId == "" {
		return 0, isShow
	}
	found, err := s.tmdb.FindByExternalId(imdbId, "imdb")
	if err != nil {
		slog.Warn("Addon Scrobble: Failed to resolve IMDb ID via TMDB", "imdbId", imdbId, "error", err)
		return 0, isShow
	}
	if isShow && len(found.TvResults) > 0 {
		return found.TvResults[0].ID, true
	}
	if !isShow && len(found.MovieResults) > 0 {
		return found.MovieResults[0].ID, false
	}
	// Fallback if mediaType was omitted or mismatched
	if len(found.TvResults) > 0 {
		return found.TvResults[0].ID, true
	}
	if len(found.MovieResults) > 0 {
		return found.MovieResults[0].ID, false
	}
	return 0, isShow
}

func (s *Service) HandleScrobble(userId uint, p ScrobblePayload) error {
	p = normalizeScrobblePayload(p)

	slog.Info("Addon Scrobble received",
		"userId", userId,
		"event", p.Event,
		"mediaType", p.MediaType,
		"tmdbId", p.TmdbID,
		"imdbId", p.ImdbID,
		"season", p.SeasonNumber,
		"episode", p.EpisodeNumber,
		"progress", p.Progress)

	isStartOrInProgress := p.Event == "start" || (p.Progress >= 5.0 && p.Progress < 80.0)
	isCompleted := p.Progress >= 80.0

	if !isStartOrInProgress && !isCompleted {
		slog.Debug("Addon Scrobble: Progress too low, ignoring", "progress", p.Progress)
		return nil
	}

	isShow := isSeriesMediaType(p.MediaType) || (p.SeasonNumber > 0 && p.EpisodeNumber > 0)

	// 1. Resolve content (by tmdbId or imdbId, falling back to TMDB /find for IMDb-only payloads)
	var content entity.Content
	var contentErr error
	if p.TmdbID > 0 {
		contentErr = s.db.Model(&entity.Content{}).Where("tmdb_id = ?", p.TmdbID).First(&content).Error
	} else if p.ImdbID != "" {
		contentErr = s.db.Model(&entity.Content{}).Where("imdb_id = ?", p.ImdbID).First(&content).Error
		if errors.Is(contentErr, gorm.ErrRecordNotFound) {
			if resolvedID, resolvedIsShow := s.resolveTmdbIDFromImdb(p.ImdbID, isShow); resolvedID > 0 {
				p.TmdbID = resolvedID
				isShow = resolvedIsShow
				// Re-check local DB by tmdb_id (entry may exist without imdb_id stored)
				contentErr = s.db.Model(&entity.Content{}).Where("tmdb_id = ?", p.TmdbID).First(&content).Error
			}
		}
	} else {
		return errors.New("scrobble missing tmdbId and imdbId")
	}

	var watched entity.Watched
	if contentErr != nil {
		if errors.Is(contentErr, gorm.ErrRecordNotFound) && p.TmdbID > 0 {
			supportedMedia := util.SupportedMediaMovie
			initialStatus := entity.WATCHING
			if isShow {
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

		// Preserve FINISHED if auto-complete hook marked the whole series as finished (BUG-017)
		var current entity.Watched
		if err := s.db.Select("status").Where("id = ?", watched.ID).Take(&current).Error; err == nil && current.Status == entity.FINISHED {
			if err := s.db.Model(&entity.Watched{}).
				Where("id = ?", watched.ID).
				Update("updated_at", now).Error; err != nil {
				slog.Error("Failed to update watched timestamp from scrobble", "error", err)
			}
		} else {
			if err := s.db.Model(&entity.Watched{}).
				Where("id = ?", watched.ID).
				Updates(map[string]any{
					"status":     entity.WATCHING,
					"updated_at": now,
				}).Error; err != nil {
				slog.Error("Failed to update watched status from scrobble", "error", err)
			}
		}
	}

	return nil
}
