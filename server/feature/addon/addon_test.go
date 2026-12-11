package addon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/media/tmdb"
	"github.com/sbondCo/Watcharr/router"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupAddonTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&entity.Content{}, &entity.Watched{}, &entity.WatchedEpisode{}))
	return db
}

func TestGetManifest(t *testing.T) {
	s := &Service{}
	m := s.GetManifest()

	assert.Equal(t, "com.watcharr.nuvio.addon", m.ID)
	assert.Equal(t, "Watcharr", m.Name)
	assert.Equal(t, addonVersion, m.Version)
	assert.Contains(t, m.Resources, "catalog")
	assert.Contains(t, m.Resources, "meta")
	assert.Contains(t, m.Types, "movie")
	assert.Contains(t, m.Types, "series")
	assert.Equal(t, len(catalogDefs), len(m.Catalogs))
	assert.NotNil(t, m.BehaviorHints)

	for _, cat := range m.Catalogs {
		assert.NotEmpty(t, cat.Type)
		assert.NotEmpty(t, cat.ID)
		assert.NotEmpty(t, cat.Name)
		assert.NotEmpty(t, cat.Extra)
		assert.Contains(t, cat.ExtraSupported, "skip")
		assert.Contains(t, cat.ExtraSupported, "genre")
		assert.Contains(t, cat.ExtraSupported, "search")
	}
}

func TestGetManifestForSubsetAndFallback(t *testing.T) {
	s := &Service{}

	subset := s.GetManifestFor([]string{"up_next_series", "watcharr_top_rated_movies"})
	require.Len(t, subset.Catalogs, 2)
	assert.Equal(t, "watcharr_up_next_series", subset.Catalogs[0].ID)
	assert.Equal(t, "watcharr_top_rated_movies", subset.Catalogs[1].ID)

	// Unknown config falls back to full manifest
	fallback := s.GetManifestFor([]string{"nonexistent"})
	assert.Equal(t, len(catalogDefs), len(fallback.Catalogs))
}

func TestParseCatalogExtras(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/?skip=10", nil)

	opts := parseCatalogExtras("skip=20&genre=Sci-Fi&search=Dune%20Part.json", c)
	assert.Equal(t, 20, opts.Skip)
	assert.Equal(t, "Sci-Fi", opts.Genre)
	assert.Equal(t, "Dune Part", opts.Search)
}

func TestGetCatalogFiltersTypeGenreSearchAndUpNext(t *testing.T) {
	db := setupAddonTestDB(t)
	s := &Service{db: db}

	movie := entity.Content{
		TmdbID:   101,
		ImdbID:   "tt0101",
		Type:     entity.MOVIE,
		Title:    "Dune: Part Two",
		Genres:   "Science Fiction, Adventure",
		Overview: "Paul Atreides unites with Chani.",
	}
	show := entity.Content{
		TmdbID:   202,
		ImdbID:   "tt0202",
		Type:     entity.SHOW,
		Title:    "Severance",
		Genres:   "Drama, Mystery, Sci-Fi",
		Overview: "Mark leads a team of office workers.",
	}
	droppedMovie := entity.Content{
		TmdbID: 303,
		ImdbID: "tt0303",
		Type:   entity.MOVIE,
		Title:  "Dropped Film",
	}
	require.NoError(t, db.Create(&movie).Error)
	require.NoError(t, db.Create(&show).Error)
	require.NoError(t, db.Create(&droppedMovie).Error)

	require.NoError(t, db.Create(&entity.Watched{
		UserID:    1,
		ContentID: &movie.ID,
		Status:    entity.WATCHING,
		Rating:    9.5,
	}).Error)
	watchedShow := entity.Watched{
		UserID:    1,
		ContentID: &show.ID,
		Status:    entity.WATCHING,
	}
	require.NoError(t, db.Create(&watchedShow).Error)
	require.NoError(t, db.Create(&entity.WatchedEpisode{
		UserID:        1,
		WatchedID:     watchedShow.ID,
		SeasonNumber:  1,
		EpisodeNumber: 2,
		Status:        entity.FINISHED,
	}).Error)
	require.NoError(t, db.Create(&entity.Watched{
		UserID:    1,
		ContentID: &droppedMovie.ID,
		Status:    entity.DROPPED,
	}).Error)

	// Up Next series sets defaultVideoId to S1E3 and puts S01E03 in releaseInfo
	upNextResp, err := s.GetCatalog(1, "series", "watcharr_up_next_series", CatalogOptions{})
	require.NoError(t, err)
	require.Len(t, upNextResp.Metas, 1)
	assert.Equal(t, "Severance", upNextResp.Metas[0].Name)
	require.NotNil(t, upNextResp.Metas[0].BehaviorHints)
	assert.Equal(t, "tt0202:1:3", upNextResp.Metas[0].BehaviorHints.DefaultVideoID)
	assert.Contains(t, upNextResp.Metas[0].ReleaseInfo, "S01E03")
	assert.NotContains(t, upNextResp.Metas[0].Description, "[")

	// Genre filter
	genreResp, err := s.GetCatalog(1, "movie", "watcharr_watching_movies", CatalogOptions{Genre: "Adventure"})
	require.NoError(t, err)
	require.Len(t, genreResp.Metas, 1)
	assert.Equal(t, "Dune: Part Two", genreResp.Metas[0].Name)

	// Top rated movies
	topResp, err := s.GetCatalog(1, "movie", "watcharr_top_rated_movies", CatalogOptions{})
	require.NoError(t, err)
	require.Len(t, topResp.Metas, 1)
	assert.Equal(t, "Dune: Part Two", topResp.Metas[0].Name)

	// Dropped movies
	dropResp, err := s.GetCatalog(1, "movie", "watcharr_dropped_movies", CatalogOptions{})
	require.NoError(t, err)
	require.Len(t, dropResp.Metas, 1)
	assert.Equal(t, "Dropped Film", dropResp.Metas[0].Name)

	// Search filter (no match)
	emptyResp, err := s.GetCatalog(1, "movie", "watcharr_watching_movies", CatalogOptions{Search: "Batman"})
	require.NoError(t, err)
	assert.Empty(t, emptyResp.Metas)
}

func TestGetMetaMarksWatchedEpisodesAndDoesNotInventPlaceholders(t *testing.T) {
	db := setupAddonTestDB(t)

	// Fake TMDB server returning 1 season with 2 episodes
	tmdbSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "/tv/202/season/1"):
			_, _ = w.Write([]byte(`{"episodes":[{"season_number":1,"episode_number":1,"name":"Pilot","air_date":"2022-02-18"},{"season_number":1,"episode_number":2,"name":"Half Loop","air_date":"2022-02-18"}]}`))
		case strings.Contains(r.URL.Path, "/find/tt9999"):
			_, _ = w.Write([]byte(`{"movie_results":[{"id":999,"title":"External Movie"}]}`))
		case strings.Contains(r.URL.Path, "/movie/999"):
			_, _ = w.Write([]byte(`{"id":999,"title":"External Movie","overview":"Resolved via IMDb","runtime":115,"release_date":"2024-05-01","vote_average":7.8}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer tmdbSrv.Close()

	tmdbClient := tmdb.NewTMDB("test-key")
	tmdbClient.SetClient(&http.Client{
		Transport: rewriteHostTransport{base: tmdbSrv.URL, rt: tmdbSrv.Client().Transport},
	})

	show := entity.Content{
		TmdbID:          202,
		ImdbID:          "tt0202",
		Type:            entity.SHOW,
		Title:           "Severance",
		NumberOfSeasons: 1,
	}
	require.NoError(t, db.Create(&show).Error)
	watched := entity.Watched{UserID: 1, ContentID: &show.ID, Status: entity.WATCHING}
	require.NoError(t, db.Create(&watched).Error)
	require.NoError(t, db.Create(&entity.WatchedEpisode{
		UserID:        1,
		WatchedID:     watched.ID,
		SeasonNumber:  1,
		EpisodeNumber: 1,
		Status:        entity.FINISHED,
	}).Error)

	s := &Service{db: db, tmdb: tmdbClient}

	// Series meta marks S1E1 as watched and leaves S1E2 unmarked
	metaResp, err := s.GetMeta(1, "series", "tt0202")
	require.NoError(t, err)
	require.Len(t, metaResp.Meta.Videos, 2)
	assert.Equal(t, "✓ Pilot", metaResp.Meta.Videos[0].Title)
	assert.Equal(t, "Half Loop", metaResp.Meta.Videos[1].Title)

	// Unknown tt ID resolves via TMDB FindByExternalId
	extResp, err := s.GetMeta(1, "movie", "tt9999")
	require.NoError(t, err)
	assert.Equal(t, "External Movie", extResp.Meta.Name)
	assert.Equal(t, "2024", extResp.Meta.ReleaseInfo)
	assert.Equal(t, "115 min", extResp.Meta.Runtime)

	// Missing TMDB client never invents 24 placeholder episodes
	sNoTmdb := &Service{db: db}
	noEpResp, err := sNoTmdb.GetMeta(1, "series", "tt0202")
	require.NoError(t, err)
	assert.Empty(t, noEpResp.Meta.Videos)
}

type rewriteHostTransport struct {
	base string
	rt   http.RoundTripper
}

func (t rewriteHostTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	newReq, err := http.NewRequestWithContext(req.Context(), req.Method, t.base+req.URL.RequestURI(), req.Body)
	if err != nil {
		return nil, err
	}
	newReq.Header = clone.Header
	return t.rt.RoundTrip(newReq)
}

func TestRouterRoutesRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	br := &router.BaseRouter{
		Router: &engine.RouterGroup,
		Cfg:    &config.ServerConfig{},
	}

	s := &Service{}
	r := NewRouter(br, s)

	assert.NotPanics(t, func() {
		r.AddRoutes()
	})

	// Default manifest endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/addon/mytoken/manifest.json", nil)
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var manifest ManifestResponse
	err := json.Unmarshal(w.Body.Bytes(), &manifest)
	assert.NoError(t, err)
	assert.Equal(t, "Watcharr", manifest.Name)
	assert.Equal(t, addonVersion, manifest.Version)
	assert.Equal(t, len(catalogDefs), len(manifest.Catalogs))

	// Configurable manifest endpoint
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest(http.MethodGet, "/addon/mytoken/c/up_next_series,hold_movies/manifest.json", nil)
	engine.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)

	var custom ManifestResponse
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &custom))
	require.Len(t, custom.Catalogs, 2)
	assert.Equal(t, "watcharr_up_next_series", custom.Catalogs[0].ID)
	assert.Equal(t, "watcharr_hold_movies", custom.Catalogs[1].ID)
}

type fakeWatchedService struct {
	db      *gorm.DB
	updated []domain.WatchedUpdateRequest
}

func (f *fakeWatchedService) AddWatched(userId uint, ar domain.WatchedAddRequest, _ domain.WatchedAddExtraProps) (entity.Watched, error) {
	ct := entity.MOVIE
	if ar.ContentType == "tv" {
		ct = entity.SHOW
	}
	c := entity.Content{TmdbID: ar.TMDBID, Type: ct, Title: "Added"}
	_ = f.db.Create(&c).Error
	w := entity.Watched{UserID: userId, ContentID: &c.ID, Status: ar.Status}
	_ = f.db.Create(&w).Error
	return w, nil
}

func (f *fakeWatchedService) UpdateWatched(userId uint, id uint, ar domain.WatchedUpdateRequest) (domain.WatchedUpdateResponse, error) {
	f.updated = append(f.updated, ar)
	_ = f.db.Model(&entity.Watched{}).Where("id = ? AND user_id = ?", id, userId).Update("status", ar.Status).Error
	return domain.WatchedUpdateResponse{}, nil
}

func (f *fakeWatchedService) GetWatchedItemById(userId uint, id uint) (entity.Watched, error) {
	var w entity.Watched
	err := f.db.Where("id = ? AND user_id = ?", id, userId).First(&w).Error
	return w, err
}

type fakeEpisodeService struct {
	calls []domain.WatchedEpisodeSetRequest
}

func (f *fakeEpisodeService) SetWatchedEpisode(_ uint, ar domain.WatchedEpisodeSetRequest) (domain.WatchedEpisodeSetResponse, error) {
	f.calls = append(f.calls, ar)
	return domain.WatchedEpisodeSetResponse{}, nil
}

func TestHandleScrobbleImdbFallbackAndCompositeId(t *testing.T) {
	db := setupAddonTestDB(t)

	tmdbSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "/find/tt0944947") {
			_, _ = w.Write([]byte(`{"tv_results":[{"id":1399,"name":"Game of Thrones"}]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer tmdbSrv.Close()

	tmdbClient := tmdb.NewTMDB("test-key")
	tmdbClient.SetClient(&http.Client{
		Transport: rewriteHostTransport{base: tmdbSrv.URL, rt: tmdbSrv.Client().Transport},
	})

	// Show exists in DB by tmdb_id only (imdb_id empty), simulating existing library item
	show := entity.Content{TmdbID: 1399, Type: entity.SHOW, Title: "Game of Thrones"}
	require.NoError(t, db.Create(&show).Error)
	watched := entity.Watched{UserID: 1, ContentID: &show.ID, Status: entity.PLANNED}
	require.NoError(t, db.Create(&watched).Error)

	fw := &fakeWatchedService{db: db}
	fe := &fakeEpisodeService{}
	s := &Service{db: db, tmdb: tmdbClient, watchedService: fw, episodeService: fe}

	// Composite Stremio ID "tt0944947:1:2" with mediaType "show" and progress 90%
	err := s.HandleScrobble(1, ScrobblePayload{
		Event:     "stop",
		MediaType: "show",
		ImdbID:    "tt0944947:1:2",
		Progress:  90.0,
	})
	require.NoError(t, err)
	require.Len(t, fe.calls, 1)
	assert.Equal(t, watched.ID, fe.calls[0].WatchedID)
	assert.Equal(t, 1, fe.calls[0].SeasonNumber)
	assert.Equal(t, 2, fe.calls[0].EpisodeNumber)
	assert.Equal(t, entity.FINISHED, fe.calls[0].Status)
}

func TestHandleSimklScrobbleFlexIntAndStartEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupAddonTestDB(t)

	show := entity.Content{TmdbID: 1399, ImdbID: "tt0944947", Type: entity.SHOW, Title: "Game of Thrones"}
	require.NoError(t, db.Create(&show).Error)
	watched := entity.Watched{UserID: 1, ContentID: &show.ID, Status: entity.PLANNED}
	require.NoError(t, db.Create(&watched).Error)

	fw := &fakeWatchedService{db: db}
	fe := &fakeEpisodeService{}
	s := &Service{db: db, watchedService: fw, episodeService: fe}
	r := &Router{s: s}

	// /scrobble/start with string TMDB ID moves PLANNED -> WATCHING
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("userId", uint(1))
	body := `{"show":{"ids":{"tmdb":"1399","imdb":"tt0944947"}},"episode":{"season":1,"number":3},"progress":10}`
	c.Request = httptest.NewRequest(http.MethodPost, "/addon/tok/scrobble/start", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	r.HandleSimklScrobble(c)

	assert.Equal(t, http.StatusOK, w.Code)
	require.Len(t, fw.updated, 1)
	assert.Equal(t, entity.WATCHING, fw.updated[0].Status)
	assert.Empty(t, fe.calls)

	// /scrobble/stop with progress 95 marks episode finished
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Set("userId", uint(1))
	body2 := `{"show":{"ids":{"tmdb":"1399","imdb":"tt0944947"}},"episode":{"season":1,"number":3},"progress":95}`
	c2.Request = httptest.NewRequest(http.MethodPost, "/addon/tok/scrobble/stop", strings.NewReader(body2))
	c2.Request.Header.Set("Content-Type", "application/json")
	r.HandleSimklScrobble(c2)

	assert.Equal(t, http.StatusOK, w2.Code)
	require.Len(t, fe.calls, 1)
	assert.Equal(t, 1, fe.calls[0].SeasonNumber)
	assert.Equal(t, 3, fe.calls[0].EpisodeNumber)
}
