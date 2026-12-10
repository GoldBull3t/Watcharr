package addon

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/feature/integration"
)

const addonVersion = "1.4.0"

// catalogOrder defines how a catalog is sorted.
type catalogOrder int

const (
	orderUpdated  catalogOrder = iota // last time the entry changed
	orderActivity                     // last watched episode (falls back to updated)
	orderRating                       // user rating, highest first
	orderPinned                       // pinned entries first, then updated
)

type catalogDef struct {
	ID        string
	Type      string // stremio type: movie | series
	Name      string
	Statuses  []entity.WatchedStatus // empty = any status
	MinRating float64                // only entries rated at least this much
	Order     catalogOrder
	UpNext    bool // show the next episode to watch
}

var catalogDefs = []catalogDef{
	{ID: "watcharr_up_next_series", Type: "series", Name: "Watcharr: Up Next", Statuses: []entity.WatchedStatus{entity.WATCHING}, Order: orderActivity, UpNext: true},
	{ID: "watcharr_up_next_movies", Type: "movie", Name: "Watcharr: Up Next", Statuses: []entity.WatchedStatus{entity.WATCHING, entity.PLANNED}, Order: orderPinned},
	{ID: "watcharr_watching_series", Type: "series", Name: "Watcharr: Watching Series", Statuses: []entity.WatchedStatus{entity.WATCHING}, Order: orderUpdated, UpNext: true},
	{ID: "watcharr_watching_movies", Type: "movie", Name: "Watcharr: Watching Movies", Statuses: []entity.WatchedStatus{entity.WATCHING}, Order: orderUpdated},
	{ID: "watcharr_planned_series", Type: "series", Name: "Watcharr: Planned Series", Statuses: []entity.WatchedStatus{entity.PLANNED}, Order: orderUpdated},
	{ID: "watcharr_planned_movies", Type: "movie", Name: "Watcharr: Planned Movies", Statuses: []entity.WatchedStatus{entity.PLANNED}, Order: orderUpdated},
	{ID: "watcharr_finished_series", Type: "series", Name: "Watcharr: Finished Series", Statuses: []entity.WatchedStatus{entity.FINISHED}, Order: orderUpdated},
	{ID: "watcharr_finished_movies", Type: "movie", Name: "Watcharr: Finished Movies", Statuses: []entity.WatchedStatus{entity.FINISHED}, Order: orderUpdated},
	{ID: "watcharr_hold_series", Type: "series", Name: "Watcharr: On Hold Series", Statuses: []entity.WatchedStatus{entity.HOLD}, Order: orderUpdated, UpNext: true},
	{ID: "watcharr_hold_movies", Type: "movie", Name: "Watcharr: On Hold Movies", Statuses: []entity.WatchedStatus{entity.HOLD}, Order: orderUpdated},
	{ID: "watcharr_dropped_series", Type: "series", Name: "Watcharr: Dropped Series", Statuses: []entity.WatchedStatus{entity.DROPPED}, Order: orderUpdated},
	{ID: "watcharr_dropped_movies", Type: "movie", Name: "Watcharr: Dropped Movies", Statuses: []entity.WatchedStatus{entity.DROPPED}, Order: orderUpdated},
	{ID: "watcharr_top_rated_series", Type: "series", Name: "Watcharr: My Top Rated Series", MinRating: 8, Order: orderRating},
	{ID: "watcharr_top_rated_movies", Type: "movie", Name: "Watcharr: My Top Rated Movies", MinRating: 8, Order: orderRating},
}

func findCatalogDef(id string) (catalogDef, bool) {
	for _, d := range catalogDefs {
		if d.ID == id {
			return d, true
		}
	}
	return catalogDef{}, false
}

var commonGenres = []string{
	"Action", "Adventure", "Animation", "Comedy", "Crime",
	"Documentary", "Drama", "Fantasy", "Horror", "Mystery",
	"Romance", "Science Fiction", "Thriller",
}

// GetManifest returns the manifest with every catalog enabled.
func (s *Service) GetManifest() ManifestResponse {
	return s.GetManifestFor(nil)
}

// GetManifestFor returns the manifest limited to the given catalogs.
// Entries may be full catalog ids ("watcharr_dropped_series") or their short
// form without the "watcharr_" prefix ("dropped_series"). An empty list
// enables all catalogs.
func (s *Service) GetManifestFor(enabled []string) ManifestResponse {
	allow := map[string]bool{}
	for _, e := range enabled {
		e = strings.TrimSpace(strings.ToLower(e))
		if e == "" {
			continue
		}
		allow[strings.TrimPrefix(e, "watcharr_")] = true
	}

	stdExtra := []Extra{{Name: "skip"}, {Name: "genre"}, {Name: "search"}}
	stdSupported := []string{"skip", "genre", "search"}

	catalogs := make([]CatalogDescriptor, 0, len(catalogDefs))
	for _, d := range catalogDefs {
		if len(allow) > 0 && !allow[strings.TrimPrefix(d.ID, "watcharr_")] {
			continue
		}
		catalogs = append(catalogs, CatalogDescriptor{
			Type:           d.Type,
			ID:             d.ID,
			Name:           d.Name,
			Extra:          stdExtra,
			ExtraSupported: stdSupported,
			Genres:         commonGenres,
		})
	}
	// A config that matches nothing would give an empty addon, fall back to all.
	if len(catalogs) == 0 && len(allow) > 0 {
		return s.GetManifestFor(nil)
	}

	return ManifestResponse{
		ID:          "com.watcharr.nuvio.addon",
		Name:        "Watcharr",
		Version:     addonVersion,
		Description: "Your Watcharr library on Android TV (NuvioTV & Stremio): Up Next with the exact next episode, watched episodes marked, and playback scrobbling.",
		Logo:        "https://raw.githubusercontent.com/sbondCo/Watcharr/main/docs/static/img/watcharr_logo.png",
		Background:  "https://raw.githubusercontent.com/sbondCo/Watcharr/main/docs/static/img/preview.png",
		Resources:   []string{"catalog", "meta"},
		Types:       []string{"movie", "series"},
		IDPrefixes:  []string{"tmdb:", "tmdb", "tt"},
		BehaviorHints: &BehaviorHints{
			Configurable:          false,
			ConfigurationRequired: false,
		},
		Catalogs: catalogs,
	}
}

type CatalogOptions struct {
	Skip   int
	Genre  string
	Search string
}

const catalogPageSize = 50

func normalizeMediaType(t string) (string, entity.ContentType, bool) {
	switch t {
	case "movie":
		return "movie", entity.MOVIE, true
	case "series", "tv", "show":
		return "series", entity.SHOW, true
	}
	return "", "", false
}

func (s *Service) GetCatalog(userId uint, mediaType string, catalogId string, opts CatalogOptions) (CatalogResponse, error) {
	mediaType, targetContentType, ok := normalizeMediaType(mediaType)
	if !ok {
		return CatalogResponse{}, errors.New("unsupported type")
	}
	def, ok := findCatalogDef(catalogId)
	if !ok {
		return CatalogResponse{}, fmt.Errorf("unknown catalog id: %s", catalogId)
	}
	if def.Type != mediaType {
		return CatalogResponse{Metas: []MetaPreview{}}, nil
	}

	var items []entity.Watched
	query := s.db.Model(&entity.Watched{}).
		Preload("Content").
		Preload("WatchedEpisodes").
		Joins("JOIN contents ON contents.id = watcheds.content_id").
		Where("watcheds.user_id = ? AND contents.type = ?", userId, targetContentType)

	if len(def.Statuses) > 0 {
		query = query.Where("watcheds.status IN ?", def.Statuses)
	}
	if def.MinRating > 0 {
		query = query.Where("watcheds.rating >= ?", def.MinRating)
	}
	if opts.Genre != "" {
		query = query.Where("LOWER(contents.genres) LIKE ?", "%"+strings.ToLower(opts.Genre)+"%")
	}
	if opts.Search != "" {
		query = query.Where("LOWER(contents.title) LIKE ?", "%"+strings.ToLower(opts.Search)+"%")
	}

	switch def.Order {
	case orderActivity:
		query = query.Order("COALESCE((SELECT MAX(we.updated_at) FROM watched_episodes we WHERE we.watched_id = watcheds.id), watcheds.updated_at) DESC")
	case orderRating:
		query = query.Order("watcheds.rating DESC, watcheds.updated_at DESC")
	case orderPinned:
		query = query.Order("watcheds.pinned DESC, watcheds.updated_at DESC")
	default:
		query = query.Order("watcheds.updated_at DESC")
	}
	if opts.Skip > 0 {
		query = query.Offset(opts.Skip)
	}

	if err := query.Limit(catalogPageSize).Find(&items).Error; err != nil {
		return CatalogResponse{}, err
	}

	metas := make([]MetaPreview, 0, len(items))
	for _, item := range items {
		if item.Content == nil {
			continue
		}
		metas = append(metas, buildPreview(item, mediaType, def.UpNext))
	}
	return CatalogResponse{Metas: metas}, nil
}

func splitGenres(g string) []string {
	var out []string
	for _, p := range strings.Split(g, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func stremioIdFor(c *entity.Content) string {
	if c.ImdbID != "" {
		return c.ImdbID
	}
	return fmt.Sprintf("tmdb:%d", c.TmdbID)
}

func buildPreview(item entity.Watched, mediaType string, upNext bool) MetaPreview {
	c := item.Content
	id := stremioIdFor(c)

	var year string
	if c.ReleaseDate != nil {
		year = strconv.Itoa(c.ReleaseDate.Year())
	}

	releaseInfo := year
	var behavior *MetaBehaviorHints
	if upNext && c.Type == entity.SHOW {
		if s, e := computeNextEpisodeLabel(item.WatchedEpisodes); s > 0 && e > 0 {
			label := fmt.Sprintf("S%02dE%02d", s, e)
			if year != "" {
				releaseInfo = label + " · " + year
			} else {
				releaseInfo = label
			}
			// Open the series directly on the episode to watch next.
			behavior = &MetaBehaviorHints{DefaultVideoID: fmt.Sprintf("%s:%d:%d", id, s, e)}
		}
	}

	desc := c.Overview
	if item.Rating > 0 {
		line := fmt.Sprintf("★ %.1f/10", item.Rating)
		if desc != "" {
			desc += "\n\n" + line
		} else {
			desc = line
		}
	}

	var imdbRating string
	if c.VoteAverage > 0 {
		imdbRating = fmt.Sprintf("%.1f", c.VoteAverage)
	}

	return MetaPreview{
		ID:            id,
		Type:          mediaType,
		Name:          c.Title,
		Poster:        integration.BuildPosterURL(c.PosterPath),
		PosterShape:   "poster",
		Background:    integration.BuildPosterURL(c.BackdropPath),
		Description:   desc,
		ReleaseInfo:   releaseInfo,
		ImdbRating:    imdbRating,
		Genres:        splitGenres(c.Genres),
		BehaviorHints: behavior,
	}
}

// computeNextEpisodeLabel returns the season/episode after the furthest
// finished episode (S1E1 when nothing has been watched).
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
