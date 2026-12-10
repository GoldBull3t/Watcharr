package watched

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/router"
)

type StaleItem struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"`
}

type LibraryHealthResponse struct {
	StaleWatchingCount int         `json:"staleWatchingCount"`
	StaleItems         []StaleItem `json:"staleItems"`
	MissingPosterCount int         `json:"missingPosterCount"`
	DuplicateCount     int         `json:"duplicateCount"`
}

func (s *Service) GetLibraryHealth(userId uint) (LibraryHealthResponse, error) {
	cutoff := time.Now().AddDate(0, -6, 0)
	var all []entity.Watched
	if err := s.db.Preload("Content").Preload("Game").Where("user_id = ?", userId).Find(&all).Error; err != nil {
		return LibraryHealthResponse{}, err
	}

	resp := LibraryHealthResponse{
		StaleItems: []StaleItem{},
	}
	seenContent := make(map[int]bool)
	seenGame := make(map[int]bool)

	for _, w := range all {
		title := ""
		hasPoster := false
		if w.Content != nil {
			title = w.Content.Title
			hasPoster = w.Content.PosterPath != ""
			if seenContent[w.Content.ID] {
				resp.DuplicateCount++
			}
			seenContent[w.Content.ID] = true
		} else if w.Game != nil {
			title = w.Game.Name
			hasPoster = w.Game.CoverID != ""
			if seenGame[w.Game.ID] {
				resp.DuplicateCount++
			}
			seenGame[w.Game.ID] = true
		}

		if !hasPoster {
			resp.MissingPosterCount++
		}

		if w.Status == entity.WATCHING && w.UpdatedAt.Before(cutoff) {
			resp.StaleWatchingCount++
			if len(resp.StaleItems) < 20 {
				resp.StaleItems = append(resp.StaleItems, StaleItem{
					ID:        w.ID,
					Title:     title,
					UpdatedAt: w.UpdatedAt.Format("2006-01-02"),
				})
			}
		}
	}

	return resp, nil
}

func (s *Service) AutoPauseStale(userId uint) (int64, error) {
	cutoff := time.Now().AddDate(0, -6, 0)
	res := s.db.Model(&entity.Watched{}).
		Where("user_id = ? AND status = ? AND updated_at < ?", userId, entity.WATCHING, cutoff).
		Update("status", entity.HOLD)
	return res.RowsAffected, res.Error
}

func (r *Router) GetLibraryHealth(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	resp, err := r.s.GetLibraryHealth(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: "failed to inspect library health"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (r *Router) AutoPauseStale(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	count, err := r.s.AutoPauseStale(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: "failed to auto-pause stale items"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"pausedCount": count})
}
