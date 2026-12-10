package addon

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/feature/integration"
	"github.com/sbondCo/Watcharr/media/tmdb"
	"gorm.io/gorm"
)

const (
	videosCacheTTL     = 6 * time.Hour
	seasonFetchWorkers = 5
	maxSeasons         = 50
)

type cachedVideos struct {
	videos  []Video
	expires time.Time
}

var (
	videosCacheMu sync.Mutex
	videosCache   = map[string]cachedVideos{}
)

func (s *Service) GetMeta(userId uint, mediaType string, id string) (MetaDetailResponse, error) {
	mediaType, _, ok := normalizeMediaType(mediaType)
	if !ok {
		return MetaDetailResponse{}, errors.New("unsupported type")
	}

	var tmdbId int
	var imdbId string
	if strings.HasPrefix(id, "tmdb:") {
		tmdbId, _ = strconv.Atoi(strings.TrimPrefix(id, "tmdb:"))
	} else if strings.HasPrefix(id, "tt") {
		// Series episode ids look like "tt123:1:2", only the first part is the show.
		imdbId = strings.SplitN(id, ":", 2)[0]
	}

	var content entity.Content
	query := s.db.Model(&entity.Content{})
	switch {
	case tmdbId > 0:
		query = query.Where("tmdb_id = ?", tmdbId)
	case imdbId != "":
		query = query.Where("imdb_id = ?", imdbId)
	default:
		return MetaDetailResponse{}, errors.New("invalid id format")
	}

	err := query.First(&content).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) || s.tmdb == nil {
			return MetaDetailResponse{}, err
		}
		// Not in the library: resolve imdb ids through tmdb, then load from tmdb.
		if tmdbId == 0 && imdbId != "" {
			found, fErr := s.tmdb.FindByExternalId(imdbId, "imdb")
			if fErr != nil {
				return MetaDetailResponse{}, fErr
			}
			if mediaType == "movie" && len(found.MovieResults) > 0 {
				tmdbId = found.MovieResults[0].ID
			} else if mediaType == "series" && len(found.TvResults) > 0 {
				tmdbId = found.TvResults[0].ID
			}
		}
		if tmdbId == 0 {
			return MetaDetailResponse{}, errors.New("content not found")
		}
		if c, fErr := s.loadContentFromTmdb(mediaType, tmdbId); fErr == nil {
			content = c
			content.ImdbID = imdbId
		} else {
			return MetaDetailResponse{}, fErr
		}
	}

	var year string
	if content.ReleaseDate != nil {
		year = strconv.Itoa(content.ReleaseDate.Year())
	}
	var runtimeStr string
	if content.Runtime > 0 {
		runtimeStr = fmt.Sprintf("%d min", content.Runtime)
	}
	var imdbRating string
	if content.VoteAverage > 0 {
		imdbRating = fmt.Sprintf("%.1f", content.VoteAverage)
	}

	meta := MetaDetail{
		ID:          id,
		Type:        mediaType,
		Name:        content.Title,
		Genres:      splitGenres(content.Genres),
		Poster:      integration.BuildPosterURL(content.PosterPath),
		Background:  integration.BuildPosterURL(content.BackdropPath),
		Description: content.Overview,
		ReleaseInfo: year,
		Runtime:     runtimeStr,
		ImdbRating:  imdbRating,
	}

	if mediaType == "series" && content.Type == entity.SHOW {
		baseId := id
		if i := strings.Index(id, ":"); i > 0 && strings.HasPrefix(id, "tt") {
			baseId = id[:i]
		}
		videos := s.seriesVideos(baseId, content.TmdbID, int(content.NumberOfSeasons))
		watched := s.watchedEpisodeSet(userId, content.ID)
		for i := range videos {
			if watched[[2]int{videos[i].Season, videos[i].Episode}] {
				videos[i].Title = "✓ " + videos[i].Title
			}
		}
		meta.Videos = videos
	}

	return MetaDetailResponse{Meta: meta}, nil
}

func (s *Service) loadContentFromTmdb(mediaType string, tmdbId int) (entity.Content, error) {
	var content entity.Content
	if mediaType == "movie" {
		m, err := s.tmdb.MovieDetails(tmdb.MovieDetailsOptions{ID: strconv.Itoa(tmdbId)})
		if err != nil {
			return content, err
		}
		content.TmdbID = m.ID
		content.Title = m.Title
		content.Overview = m.Overview
		content.PosterPath = m.PosterPath
		content.BackdropPath = m.BackdropPath
		content.VoteAverage = m.VoteAverage
		content.Runtime = m.Runtime
		content.Type = entity.MOVIE
		if t, err := time.Parse("2006-01-02", m.ReleaseDate); err == nil {
			content.ReleaseDate = &t
		}
		return content, nil
	}
	sh, err := s.tmdb.ShowDetails(tmdb.ShowDetailsOptions{ID: strconv.Itoa(tmdbId)})
	if err != nil {
		return content, err
	}
	content.TmdbID = sh.ID
	content.Title = sh.Name
	content.Overview = sh.Overview
	content.PosterPath = sh.PosterPath
	content.BackdropPath = sh.BackdropPath
	content.VoteAverage = sh.VoteAverage
	content.NumberOfSeasons = uint32(sh.NumberOfSeasons)
	content.Type = entity.SHOW
	if t, err := time.Parse("2006-01-02", sh.FirstAirDate); err == nil {
		content.ReleaseDate = &t
	}
	return content, nil
}

// watchedEpisodeSet returns the finished episodes of a show for the user,
// keyed by {season, episode}.
func (s *Service) watchedEpisodeSet(userId uint, contentId int) map[[2]int]bool {
	set := map[[2]int]bool{}
	if contentId == 0 || s.db == nil {
		return set
	}
	var w entity.Watched
	err := s.db.Model(&entity.Watched{}).
		Preload("WatchedEpisodes").
		Where("user_id = ? AND content_id = ?", userId, contentId).
		First(&w).Error
	if err != nil {
		return set
	}
	for _, ep := range w.WatchedEpisodes {
		if ep.Status == entity.FINISHED {
			set[[2]int{ep.SeasonNumber, ep.EpisodeNumber}] = true
		}
	}
	return set
}

// seriesVideos returns the real episode list from tmdb (cached). Seasons are
// fetched concurrently. It never invents placeholder episodes.
func (s *Service) seriesVideos(stremioId string, tmdbId int, numSeasons int) []Video {
	if s.tmdb == nil || tmdbId <= 0 {
		return nil
	}
	if numSeasons <= 0 {
		numSeasons = 1
	}
	if numSeasons > maxSeasons {
		numSeasons = maxSeasons
	}

	key := fmt.Sprintf("%s|%d|%d", stremioId, tmdbId, numSeasons)
	videosCacheMu.Lock()
	if c, ok := videosCache[key]; ok && time.Now().Before(c.expires) {
		videosCacheMu.Unlock()
		return append([]Video(nil), c.videos...)
	}
	videosCacheMu.Unlock()

	tmdbIdStr := strconv.Itoa(tmdbId)
	perSeason := make([][]Video, numSeasons)
	sem := make(chan struct{}, seasonFetchWorkers)
	var wg sync.WaitGroup
	for i := 0; i < numSeasons; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int) {
			defer wg.Done()
			defer func() { <-sem }()
			sd, err := s.tmdb.SeasonDetails(tmdbIdStr, strconv.Itoa(idx+1))
			if err != nil {
				return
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
				title := ep.Name
				if title == "" {
					title = fmt.Sprintf("Episode %d", ep.EpisodeNumber)
				}
				perSeason[idx] = append(perSeason[idx], Video{
					ID:        fmt.Sprintf("%s:%d:%d", stremioId, ep.SeasonNumber, ep.EpisodeNumber),
					Title:     title,
					Season:    ep.SeasonNumber,
					Episode:   ep.EpisodeNumber,
					Released:  released,
					Thumbnail: thumb,
					Overview:  ep.Overview,
				})
			}
		}(i)
	}
	wg.Wait()

	var videos []Video
	for _, v := range perSeason {
		videos = append(videos, v...)
	}

	// Only cache complete, non-empty results so a tmdb hiccup is retried.
	if len(videos) > 0 {
		videosCacheMu.Lock()
		videosCache[key] = cachedVideos{videos: videos, expires: time.Now().Add(videosCacheTTL)}
		videosCacheMu.Unlock()
	}
	return append([]Video(nil), videos...)
}
