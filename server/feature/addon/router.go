package addon

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/router"
)

// flexInt unmarshals a JSON number or numeric string (e.g. 1399 or "1399") into an int.
type flexInt int

func (fi *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*fi = 0
		return nil
	}
	var n int
	if err := json.Unmarshal(b, &n); err == nil {
		*fi = flexInt(n)
		return nil
	}
	var str string
	if err := json.Unmarshal(b, &str); err == nil {
		str = strings.TrimSpace(str)
		if str == "" {
			*fi = 0
			return nil
		}
		if parsed, err := strconv.Atoi(str); err == nil {
			*fi = flexInt(parsed)
			return nil
		}
	}
	*fi = 0
	return nil
}

type Router struct {
	br *router.BaseRouter
	s  *Service
}

func NewRouter(br *router.BaseRouter, service *Service) *Router {
	return &Router{
		br: br,
		s:  service,
	}
}

// AddonAuthMiddleware authenticates using token from path parameter or query string
func (r *Router) AddonAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Param("token")
		if token == "" {
			token = c.Query("token")
		}
		if token == "" {
			token = c.Query("apiKey")
		}
		if token == "" {
			headerToken := c.GetHeader("Authorization")
			if strings.HasPrefix(headerToken, "Bearer ") {
				token = strings.TrimPrefix(headerToken, "Bearer ")
			}
		}

		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, router.ErrorResponse{
				Error: "Token do Addon não fornecido.",
			})
			return
		}

		userId, err := r.s.Authenticate(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, router.ErrorResponse{
				Error: "Token de autenticação do Addon inválido ou expirado.",
			})
			return
		}

		c.Set("userId", userId)
		c.Next()
	}
}

func (r *Router) AddRoutes() {
	authMw := r.AddonAuthMiddleware()

	// CORS support specifically for Stremio / NuvioTV webview and TV clients
	cors := func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}

	// Default install url: /addon/:token/manifest.json (all catalogs).
	// Custom install url:  /addon/:token/c/dropped_series,top_rated_movies/manifest.json
	// (only the listed catalogs; stremio keeps this prefix for all later requests).
	for _, base := range []string{"/addon/:token", "/addon/:token/c/:cfg"} {
		g := r.br.Router.Group(base)
		g.Use(cors)

		// Manifest is public metadata - never 401s so NuvioTV can always read the catalog list.
		g.GET("/manifest.json", r.GetManifest)

		// Catalog (supports /catalog/:type/:id.json and /catalog/:type/:id/:extra.json)
		g.GET("/catalog/:type/:id", authMw, r.GetCatalog)
		g.GET("/catalog/:type/:id/:extra", authMw, r.GetCatalog)

		// Meta (matches both /meta/:type/:id and with extra)
		g.GET("/meta/:type/:id", authMw, r.GetMeta)
		g.GET("/meta/:type/:id/:extra", authMw, r.GetMeta)

		// Scrobble / Playback hook, plus Simkl-compatible endpoints for NuvioTV native fallback
		g.POST("/scrobble", authMw, r.HandleScrobble)
		g.POST("/scrobble/stop", authMw, r.HandleSimklScrobble)
		g.POST("/scrobble/start", authMw, r.HandleSimklScrobble)
	}
}
func (r *Router) GetManifest(c *gin.Context) {
	var enabled []string
	if cfg := c.Param("cfg"); cfg != "" {
		enabled = strings.Split(cfg, ",")
	}
	manifest := r.s.GetManifestFor(enabled)
	c.JSON(http.StatusOK, manifest)
}

func (r *Router) GetCatalog(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	mediaType := c.Param("type")
	catalogId := c.Param("id")
	catalogId = strings.TrimSuffix(catalogId, ".json")
	extra := c.Param("extra")

	opts := parseCatalogExtras(extra, c)

	resp, err := r.s.GetCatalog(userId, mediaType, catalogId, opts)
	if err != nil {
		c.JSON(http.StatusOK, CatalogResponse{Metas: []MetaPreview{}})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func parseCatalogExtras(extra string, c *gin.Context) CatalogOptions {
	opts := CatalogOptions{
		Genre:  strings.TrimSpace(c.Query("genre")),
		Search: strings.TrimSpace(c.Query("search")),
	}
	if qs := c.Query("skip"); qs != "" {
		if val, err := strconv.Atoi(qs); err == nil && val > 0 {
			opts.Skip = val
		}
	}

	extra = strings.TrimSuffix(extra, ".json")
	for _, part := range strings.Split(extra, "&") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := kv[0]
		val, err := url.QueryUnescape(kv[1])
		if err != nil {
			val = kv[1]
		}
		val = strings.TrimSpace(val)
		switch key {
		case "skip":
			if parsed, err := strconv.Atoi(val); err == nil && parsed > 0 {
				opts.Skip = parsed
			}
		case "genre":
			if val != "" {
				opts.Genre = val
			}
		case "search":
			if val != "" {
				opts.Search = val
			}
		}
	}
	return opts
}

func (r *Router) GetMeta(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	mediaType := c.Param("type")
	id := c.Param("id")
	id = strings.TrimSuffix(id, ".json")

	resp, err := r.s.GetMeta(userId, mediaType, id)
	if err != nil {
		c.JSON(http.StatusNotFound, router.ErrorResponse{
			Error: fmt.Sprintf("Metadados não encontrados: %s", err.Error()),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (r *Router) HandleScrobble(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	var payload ScrobblePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "Payload de scrobble inválido."})
		return
	}

	if err := r.s.HandleScrobble(userId, payload); err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Progresso sincronizado com sucesso no Watcharr"})
}

// HandleSimklScrobble handles Simkl-format scrobbles if NuvioTV is configured to direct to this host
func (r *Router) HandleSimklScrobble(c *gin.Context) {
	userId := c.MustGet("userId").(uint)

	// Simkl/Trakt-compatible scrobble body structure (accepts numeric or string TMDB IDs)
	var simklBody struct {
		Movie *struct {
			Title string `json:"title"`
			Year  int    `json:"year"`
			IDs   struct {
				TMDB flexInt `json:"tmdb"`
				IMDb string  `json:"imdb"`
			} `json:"ids"`
		} `json:"movie"`
		Show *struct {
			Title string `json:"title"`
			Year  int    `json:"year"`
			IDs   struct {
				TMDB flexInt `json:"tmdb"`
				IMDb string  `json:"imdb"`
			} `json:"ids"`
		} `json:"show"`
		Episode *struct {
			Season int `json:"season"`
			Number int `json:"number"`
		} `json:"episode"`
		Progress float64 `json:"progress"`
	}

	if err := c.ShouldBindJSON(&simklBody); err != nil {
		slog.Warn("HandleSimklScrobble: Failed to bind JSON payload", "userId", userId, "error", err)
		c.JSON(http.StatusOK, gin.H{"result": "OK"})
		return
	}

	event := "stop"
	if strings.HasSuffix(c.Request.URL.Path, "/start") {
		event = "start"
	}

	payload := ScrobblePayload{
		Event:    event,
		Progress: simklBody.Progress,
	}

	if simklBody.Movie != nil {
		payload.MediaType = "movie"
		payload.TmdbID = int(simklBody.Movie.IDs.TMDB)
		payload.ImdbID = simklBody.Movie.IDs.IMDb
	} else if simklBody.Show != nil {
		payload.MediaType = "series"
		payload.TmdbID = int(simklBody.Show.IDs.TMDB)
		payload.ImdbID = simklBody.Show.IDs.IMDb
		if simklBody.Episode != nil {
			payload.SeasonNumber = simklBody.Episode.Season
			payload.EpisodeNumber = simklBody.Episode.Number
		}
	}

	if err := r.s.HandleScrobble(userId, payload); err != nil {
		slog.Error("HandleSimklScrobble: Scrobble processing failed",
			"userId", userId,
			"event", event,
			"imdbId", payload.ImdbID,
			"tmdbId", payload.TmdbID,
			"error", err)
	}

	c.JSON(http.StatusOK, gin.H{"result": "OK", "action": "scrobble_recorded"})
}
