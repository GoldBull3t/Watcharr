package activity

import (
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"gorm.io/gorm"
)

func Get(
	db *gorm.DB,
	userId uint,
	watchedId uint,
) ([]entity.Activity, error) {
	activity := new([]entity.Activity)
	res := db.Model(&entity.Activity{}).
		Where("user_id = ? AND watched_id = ?", userId, watchedId).
		Find(&activity)
	if res.Error != nil {
		slog.Error("Get: Query failed!", "error", res.Error)
		return []entity.Activity{}, errors.New("failed getting activity")
	}
	return *activity, nil
}

// Update activity. Currently only allows updating custom_date (needs refactoring if other edits are allowed).
func Update(
	db *gorm.DB,
	userId uint,
	id uint,
	activityUpdateRequest domain.ActivityUpdateRequest,
) error {
	if id == 0 {
		return errors.New("id must be set to update an activity")
	}
	if activityUpdateRequest.CustomDate.IsZero() {
		return errors.New("customDate must be set to update an activity")
	}
	res := db.
		Model(&entity.Activity{}).
		Where("user_id = ? AND id = ?", userId, id).
		Update("custom_date", activityUpdateRequest.CustomDate)
	if res.Error != nil {
		slog.Error("Update: Query failed!", "error", res.Error)
		return errors.New("query failed")
	}
	if res.RowsAffected < 1 {
		slog.Error("Update: No activities were updated.")
		return errors.New("no rows affected")
	}
	slog.Debug("Update: Updated activity", "updated_activity", id)
	return nil
}

func Delete(db *gorm.DB, userId uint, id uint) error {
	if id == 0 {
		return errors.New("an id wasn't provided")
	}
	res := db.
		Unscoped().
		Where("user_id = ?", userId).
		Delete(&entity.Activity{}, id)
	if res.Error != nil {
		slog.Error("Delete: Query failed!", "error", res.Error)
		return errors.New("query failed")
	}
	if res.RowsAffected < 1 {
		slog.Error("Delete: No activities were deleted.")
		return errors.New("no rows affected")
	}
	return nil
}

// CleanupOldActivities permanently removes soft-deleted activities older than 90 days
// and legacy unsupported activity types (such as SEASON_ADDED_AUTO).
func CleanupOldActivities(db *gorm.DB) {
	if db == nil {
		return
	}
	cutoff := time.Now().AddDate(0, -3, 0)
	res := db.Unscoped().
		Where("(deleted_at IS NOT NULL AND deleted_at < ?) OR type = ?", cutoff, "SEASON_ADDED_AUTO").
		Delete(&entity.Activity{})
	if res.Error != nil {
		slog.Error("CleanupOldActivities: Failed to hard-delete old activities!", "error", res.Error)
		return
	}
	if res.RowsAffected > 0 {
		slog.Info("CleanupOldActivities: Purged old soft-deleted and legacy activities", "rows", res.RowsAffected)
	}
}

func AddRewatch(
	db *gorm.DB,
	userId uint,
	watchedId uint,
	customDate time.Time,
	note string,
) (entity.Activity, error) {
	if watchedId == 0 {
		return entity.Activity{}, errors.New("watchedId must be set")
	}
	var w entity.Watched
	if err := db.Where("id = ? AND user_id = ?", watchedId, userId).First(&w).Error; err != nil {
		return entity.Activity{}, errors.New("watched entry not found")
	}
	if customDate.IsZero() {
		customDate = time.Now()
	}
	payload, _ := json.Marshal(map[string]any{
		"status":  entity.FINISHED,
		"rewatch": true,
		"note":    note,
	})
	act := entity.Activity{
		UserID:      userId,
		WatchedID:   watchedId,
		Type:        entity.STATUS_CHANGED,
		Data:        string(payload),
		CustomDate:  &customDate,
		CountAsPlay: true,
	}
	if err := db.Create(&act).Error; err != nil {
		return entity.Activity{}, errors.New("failed to record rewatch")
	}
	return act, nil
}

func AddGameSession(
	db *gorm.DB,
	userId uint,
	watchedId uint,
	delta float64,
	total float64,
) (entity.Activity, error) {
	if watchedId == 0 || delta <= 0 {
		return entity.Activity{}, errors.New("invalid game session params")
	}
	var w entity.Watched
	if err := db.Where("id = ? AND user_id = ?", watchedId, userId).First(&w).Error; err != nil {
		return entity.Activity{}, errors.New("watched entry not found")
	}
	payload, _ := json.Marshal(map[string]any{
		"gameSession": true,
		"delta":       delta,
		"total":       total,
	})
	act := entity.Activity{
		UserID:      userId,
		WatchedID:   watchedId,
		Type:        entity.STATUS_CHANGED,
		Data:        string(payload),
		CountAsPlay: false,
	}
	if err := db.Create(&act).Error; err != nil {
		return entity.Activity{}, errors.New("failed to record game session")
	}
	return act, nil
}
