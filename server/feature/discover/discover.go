package discover

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/media/tmdb"
	"gorm.io/gorm"
)

type Service struct {
	db   *gorm.DB
	cfg  *config.ServerConfig
	tmdb *tmdb.TMDB
}

func NewService(
	db *gorm.DB,
	cfg *config.ServerConfig,
	tmdb *tmdb.TMDB,
) *Service {
	return &Service{
		db,
		cfg,
		tmdb,
	}
}

// `Limit` is not supported.
func (s *Service) Discover(
	// User request
	r domain.DiscoverRequest,
	// Extra data
	meta domain.DiscoverRequestMeta,
) (domain.DiscoverResponse, error) {
	resp := domain.DiscoverResponse{}

	switch r.Type {
	case domain.SearchTypeMulti:
		return s.DiscoverMulti(r, meta)
	case domain.SearchTypeShow:
		return s.DiscoverTv(r, meta)
	case domain.SearchTypePerson:
		return s.DiscoverPeople(r, meta)
	case domain.SearchTypeMovie:
		return s.DiscoverMovie(r, meta)
	case domain.SearchTypeGame:
		return s.DiscoverGame(r, meta)
	}
	return resp, nil
}

// Discover Multi. Just for tmdb.
func (s *Service) DiscoverMulti(
	r domain.DiscoverRequest,
	meta domain.DiscoverRequestMeta,
) (domain.DiscoverResponse, error) {
	resp := domain.DiscoverResponse{}
	var err error
	switch r.Filter {
	case domain.DiscoverFilterTrending:
		err = s.discoverMultiTrending(tmdb.TrendingTypeAll, meta, &resp)
	case domain.DiscoverFilterInTheatres:
		err = s.discoverMovieWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{
			ReleaseDateMin:  time.Now().AddDate(0, 0, -40),
			ReleaseDateMax:  time.Now().AddDate(0, 0, 2),
			WithReleaseType: "2|3",
		}), meta, &resp)
	default:
		slog.Error("DiscoverMulti: Unsupported filter.")
		return resp, errors.New("unsupported filter")
	}
	return resp, err
}

func hasCustomDiscoverFilters(r domain.DiscoverRequest) bool {
	return r.Genre != "" || r.Year != "" || r.MinRating > 0 || r.WatchProviders != ""
}

func parseYearBounds(yearFilter string) (time.Time, time.Time) {
	if yearFilter == "" {
		return time.Time{}, time.Time{}
	}
	if yearFilter == "classic" {
		return time.Time{}, time.Date(1989, 12, 31, 23, 59, 59, 0, time.UTC)
	}
	if strings.HasSuffix(yearFilter, "s") && len(yearFilter) == 5 {
		if dec, err := strconv.Atoi(yearFilter[:4]); err == nil && dec >= 1900 {
			return time.Date(dec, 1, 1, 0, 0, 0, 0, time.UTC),
				time.Date(dec+9, 12, 31, 23, 59, 59, 0, time.UTC)
		}
	}
	if yr, err := strconv.Atoi(yearFilter); err == nil && yr >= 1900 && yr <= 2100 {
		return time.Date(yr, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(yr, 12, 31, 23, 59, 59, 0, time.UTC)
	}
	return time.Time{}, time.Time{}
}

func buildDiscoverOptions(r domain.DiscoverRequest, meta domain.DiscoverRequestMeta, base tmdb.DiscoverOptions) tmdb.DiscoverOptions {
	base.Language = meta.Language
	if r.Genre != "" {
		base.WithGenres = r.Genre
	}
	if r.MinRating > 0 {
		base.VoteAverageMin = r.MinRating
	}
	if r.WatchProviders != "" {
		base.WithWatchProviders = r.WatchProviders
		base.WatchRegion = meta.Region
	}
	if base.ReleaseDateMin.IsZero() && base.ReleaseDateMax.IsZero() && r.Year != "" {
		minD, maxD := parseYearBounds(r.Year)
		base.ReleaseDateMin = minD
		base.ReleaseDateMax = maxD
	}
	return base
}

// Discover movies.
func (s *Service) DiscoverMovie(
	r domain.DiscoverRequest,
	meta domain.DiscoverRequestMeta,
) (domain.DiscoverResponse, error) {
	resp := domain.DiscoverResponse{}
	var err error
	switch r.Filter {
	case domain.DiscoverFilterTrending:
		if hasCustomDiscoverFilters(r) {
			err = s.discoverMovieWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{}), meta, &resp)
		} else {
			err = s.discoverMultiTrending(tmdb.TrendingTypeMovie, meta, &resp)
		}
	case domain.DiscoverFilterInTheatres:
		err = s.discoverMovieWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{
			ReleaseDateMin:  time.Now().AddDate(0, 0, -40),
			ReleaseDateMax:  time.Now().AddDate(0, 0, 2),
			WithReleaseType: "2|3",
		}), meta, &resp)
	case domain.DiscoverFilterUpcoming:
		err = s.discoverMovieWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{
			ReleaseDateMin:  time.Now(),
			ReleaseDateMax:  time.Now().AddDate(0, 1, 0),
			WithReleaseType: "2|3",
		}), meta, &resp)
	case domain.DiscoverFilterPopular:
		err = s.discoverMovieWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{}), meta, &resp)
	default:
		slog.Error("DiscoverMovie: Unsupported filter.")
		return resp, errors.New("unsupported filter")
	}
	return resp, err
}

// Discover shows.
func (s *Service) DiscoverTv(
	r domain.DiscoverRequest,
	meta domain.DiscoverRequestMeta,
) (domain.DiscoverResponse, error) {
	resp := domain.DiscoverResponse{}
	var err error
	switch r.Filter {
	case domain.DiscoverFilterTrending:
		if hasCustomDiscoverFilters(r) {
			err = s.discoverTvWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{}), meta, &resp)
		} else {
			err = s.discoverMultiTrending(tmdb.TrendingTypeShow, meta, &resp)
		}
	case domain.DiscoverFilterUpcoming:
		err = s.discoverTvWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{
			ReleaseDateMin:  time.Now(),
			ReleaseDateMax:  time.Now().AddDate(0, 1, 0),
			WithReleaseType: "2|3",
		}), meta, &resp)
	case domain.DiscoverFilterPopular:
		err = s.discoverTvWithOptions(buildDiscoverOptions(r, meta, tmdb.DiscoverOptions{}), meta, &resp)
	default:
		slog.Error("DiscoverMovie: Unsupported filter.")
		return resp, errors.New("unsupported filter")
	}
	return resp, err
}

// Discover people.
func (s *Service) DiscoverPeople(
	r domain.DiscoverRequest,
	meta domain.DiscoverRequestMeta,
) (domain.DiscoverResponse, error) {
	resp := domain.DiscoverResponse{}
	var err error
	switch r.Filter {
	case domain.DiscoverFilterTrending:
		err = s.discoverMultiTrending(tmdb.TrendingTypePerson, meta, &resp)
	case domain.DiscoverFilterPopular:
		err = s.discoverPeoplePopular(meta, &resp)
	default:
		slog.Error("DiscoverMulti: Unsupported filter.")
		return resp, errors.New("unsupported filter")
	}
	return resp, err
}

// Discover games.
func (s *Service) DiscoverGame(
	r domain.DiscoverRequest,
	meta domain.DiscoverRequestMeta,
) (domain.DiscoverResponse, error) {
	resp := domain.DiscoverResponse{}
	var err error
	switch r.Filter {
	case domain.DiscoverFilterTrending:
		err = s.discoverGameTrending(&resp)
	case domain.DiscoverFilterUpcoming:
		err = s.discoverGameUpcoming(&resp)
	default:
		slog.Error("DiscoverGame: Unsupported filter.")
		return resp, errors.New("unsupported filter")
	}
	return resp, err
}

// Discover anything that is trending on TMDB (including combined).
func (s *Service) discoverMultiTrending(
	t tmdb.TrendingType,
	meta domain.DiscoverRequestMeta,
	resp *domain.DiscoverResponse,
) error {
	tmdbRes, err := s.tmdb.Trending(t, meta.PageParams.Page, meta.Region, meta.Language)
	if err != nil {
		slog.Error("discoverMulti: Failed to search tmdb!", "error", err)
		return err
	}
	for _, v := range tmdbRes.Results {
		resp.Results = append(
			resp.Results,
			v.AsMedia(),
		)
	}
	resp.Page = tmdbRes.Page
	resp.TotalPages = tmdbRes.TotalPages
	resp.TotalResults = int64(tmdbRes.TotalResults)
	return nil
}

func (s *Service) discoverMovieWithOptions(
	opts tmdb.DiscoverOptions,
	meta domain.DiscoverRequestMeta,
	resp *domain.DiscoverResponse,
) error {
	tmdbRes, err := s.tmdb.DiscoverMovies(
		opts,
		meta.PageParams.Page,
		meta.Region,
	)
	if err != nil {
		slog.Error("discoverMovieWithOptions: Failed to search tmdb!",
			"error", err)
		return errors.New("content request failed")
	}
	for _, v := range tmdbRes.Results {
		resp.Results = append(
			resp.Results,
			v.AsMedia(),
		)
	}
	resp.Page = tmdbRes.Page
	resp.TotalPages = tmdbRes.TotalPages
	resp.TotalResults = int64(tmdbRes.TotalResults)
	return nil
}

func (s *Service) discoverTvWithOptions(
	opts tmdb.DiscoverOptions,
	meta domain.DiscoverRequestMeta,
	resp *domain.DiscoverResponse,
) error {
	tmdbRes, err := s.tmdb.DiscoverShows(
		opts,
		meta.PageParams.Page,
		meta.Region,
	)
	if err != nil {
		slog.Error("discoverTvWithOptions: Failed to search tmdb!",
			"error", err)
		return errors.New("content request failed")
	}
	for _, v := range tmdbRes.Results {
		resp.Results = append(
			resp.Results,
			v.AsMedia(),
		)
	}
	resp.Page = tmdbRes.Page
	resp.TotalPages = tmdbRes.TotalPages
	resp.TotalResults = int64(tmdbRes.TotalResults)
	return nil
}

func (s *Service) discoverPeoplePopular(
	meta domain.DiscoverRequestMeta,
	resp *domain.DiscoverResponse,
) error {
	tmdbRes, err := s.tmdb.PopularPeople(
		meta.PageParams.Page,
		meta.Language,
	)
	if err != nil {
		slog.Error("discoverPeoplePopular: Failed to search tmdb!",
			"error", err)
		return errors.New("content request failed")
	}
	for _, v := range tmdbRes.Results {
		resp.Results = append(
			resp.Results,
			v.AsMedia(),
		)
	}
	resp.Page = tmdbRes.Page
	resp.TotalPages = tmdbRes.TotalPages
	resp.TotalResults = int64(tmdbRes.TotalResults)
	return nil
}

func (s *Service) discoverGameTrending(
	resp *domain.DiscoverResponse,
) error {
	igdbRes, err := s.cfg.TWITCH.Trending()
	if err != nil {
		slog.Error("discoverGameTrending: Failed to search igdb!", "error", err)
		return errors.New("content request failed")
	}
	for _, v := range igdbRes {
		resp.Results = append(
			resp.Results,
			v.AsMedia(),
		)
	}
	resp.Page = 1
	resp.TotalPages = 1
	resp.TotalResults = int64(len(igdbRes))
	return nil
}

func (s *Service) discoverGameUpcoming(
	resp *domain.DiscoverResponse,
) error {
	igdbRes, err := s.cfg.TWITCH.Upcoming()
	if err != nil {
		slog.Error("discoverGameUpcoming: Failed to search igdb!", "error", err)
		return errors.New("content request failed")
	}
	for _, v := range igdbRes {
		resp.Results = append(
			resp.Results,
			v.AsMedia(),
		)
	}
	resp.Page = 1
	resp.TotalPages = 1
	resp.TotalResults = int64(len(igdbRes))
	return nil
}
