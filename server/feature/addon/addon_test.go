package addon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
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
	assert.Equal(t, "1.3.0", m.Version)
	assert.Contains(t, m.Resources, "catalog")
	assert.Contains(t, m.Resources, "meta")
	assert.Contains(t, m.Types, "movie")
	assert.Contains(t, m.Types, "series")
	assert.Equal(t, 7, len(m.Catalogs))
	assert.NotNil(t, m.BehaviorHints)

	// Ensure each catalog strictly contains required Stremio fields & extras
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

func TestGetCatalogFiltersTypeGenreSearch(t *testing.T) {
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
	require.NoError(t, db.Create(&movie).Error)
	require.NoError(t, db.Create(&show).Error)

	require.NoError(t, db.Create(&entity.Watched{
		UserID:    1,
		ContentID: &movie.ID,
		Status:    entity.WATCHING,
	}).Error)
	require.NoError(t, db.Create(&entity.Watched{
		UserID:    1,
		ContentID: &show.ID,
		Status:    entity.WATCHING,
	}).Error)

	// Series catalog must return only the series, never polluted by movies
	seriesResp, err := s.GetCatalog(1, "series", "watcharr_watching_series", CatalogOptions{})
	require.NoError(t, err)
	require.Len(t, seriesResp.Metas, 1)
	assert.Equal(t, "Severance", seriesResp.Metas[0].Name)

	// Genre filter
	genreResp, err := s.GetCatalog(1, "movie", "watcharr_watching_movies", CatalogOptions{Genre: "Adventure"})
	require.NoError(t, err)
	require.Len(t, genreResp.Metas, 1)
	assert.Equal(t, "Dune: Part Two", genreResp.Metas[0].Name)

	// Search filter (no match)
	emptyResp, err := s.GetCatalog(1, "movie", "watcharr_watching_movies", CatalogOptions{Search: "Batman"})
	require.NoError(t, err)
	assert.Empty(t, emptyResp.Metas)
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

	// Must not panic on route registration
	assert.NotPanics(t, func() {
		r.AddRoutes()
	})

	// Test manifest endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/addon/mytoken/manifest.json", nil)
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var manifest ManifestResponse
	err := json.Unmarshal(w.Body.Bytes(), &manifest)
	assert.NoError(t, err)
	assert.Equal(t, "Watcharr", manifest.Name)
	assert.Equal(t, "1.3.0", manifest.Version)
	assert.Equal(t, 7, len(manifest.Catalogs))
}
