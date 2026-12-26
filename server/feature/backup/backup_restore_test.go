package backup

import (
	"testing"

	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
)

func TestRestoreJSON_PreservesFollowAndImages(t *testing.T) {
	testutil.SetupLogging()
	db := testutil.SetupDB(t)

	img := entity.Image{Path: "/img/test-avatar.png", BlurHash: "L6PZfSi_.AyE_3t7t7R**0o#DgR4"}
	if err := db.Create(&img).Error; err != nil {
		t.Fatalf("failed to seed image: %v", err)
	}
	u1 := entity.User{Username: "u1_follow", Type: entity.WATCHARR_USER, AvatarID: &img.ID}
	u2 := entity.User{Username: "u2_follow", Type: entity.WATCHARR_USER}
	if err := db.Create(&u1).Error; err != nil {
		t.Fatalf("failed to seed u1: %v", err)
	}
	if err := db.Create(&u2).Error; err != nil {
		t.Fatalf("failed to seed u2: %v", err)
	}
	fl := entity.Follow{UserID: u1.ID, FollowedUserID: u2.ID}
	if err := db.Create(&fl).Error; err != nil {
		t.Fatalf("failed to seed follow: %v", err)
	}

	cfg := &config.ServerConfig{}
	cfg.SetBackupEnabled(true)
	cfg.SetBackupRetention(3)
	s := NewService(db, cfg)
	s.backupDir = t.TempDir()

	info, err := s.CreateBackup(false, "json")
	if err != nil {
		t.Fatalf("CreateBackup(json) failed: %v", err)
	}

	// Wipe Follow and restore from backup
	db.Exec("DELETE FROM follows")
	db.Exec("UPDATE users SET avatar_id = NULL")
	db.Exec("DELETE FROM images")

	if err := s.RestoreBackup(info.Filename); err != nil {
		t.Fatalf("RestoreBackup failed: %v", err)
	}

	var followCount, imgCount int64
	db.Model(&entity.Follow{}).Count(&followCount)
	db.Model(&entity.Image{}).Count(&imgCount)
	if followCount != 1 {
		t.Fatalf("expected 1 follow row after restore, got %d", followCount)
	}
	if imgCount != 1 {
		t.Fatalf("expected 1 image row after restore, got %d", imgCount)
	}
}
