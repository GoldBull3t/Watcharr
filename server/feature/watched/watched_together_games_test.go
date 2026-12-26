package watched

import (
	"testing"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
)

func TestWatchTogether_WithGamesDoesNotBreakNotIn(t *testing.T) {
	testutil.SetupLogging()
	db := testutil.SetupDB(t)
	s := NewService(db, nil, nil, nil)

	userA := entity.User{Username: "alice_games", Type: entity.WATCHARR_USER}
	userB := entity.User{Username: "bob_games", Type: entity.WATCHARR_USER}
	db.Create(&userA)
	db.Create(&userB)

	movie := entity.Content{TmdbID: 9991, Type: entity.MOVIE, Title: "Shared Movie"}
	db.Create(&movie)
	game := entity.Game{IgdbID: 8881, Name: "Test Game"}
	db.Create(&game)

	// Both users have a FINISHED game (ContentID == nil) which previously poisoned NOT IN (..., NULL).
	db.Create(&entity.Watched{UserID: userA.ID, GameID: &game.ID, Status: entity.FINISHED})
	db.Create(&entity.Watched{UserID: userB.ID, GameID: &game.ID, Status: entity.FINISHED})

	// User A plans to watch movie; User B has not watched it.
	db.Create(&entity.Watched{UserID: userA.ID, ContentID: &movie.ID, Status: entity.PLANNED})

	resp, err := s.GetWatchTogether(userA.ID, userB.ID, "unwatched")
	if err != nil {
		t.Fatalf("GetWatchTogether(unwatched) failed: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ContentID != movie.ID {
		t.Fatalf("expected 1 unwatched movie despite games present, got %+v", resp.Items)
	}

	// User B finished a different movie with rating 9.
	movie2 := entity.Content{TmdbID: 9992, Type: entity.MOVIE, Title: "Recommended Movie"}
	db.Create(&movie2)
	db.Create(&entity.Watched{UserID: userB.ID, ContentID: &movie2.ID, Status: entity.FINISHED, Rating: 9})

	rec, err := s.GetWatchTogether(userA.ID, userB.ID, "recommended")
	if err != nil {
		t.Fatalf("GetWatchTogether(recommended) failed: %v", err)
	}
	if len(rec.Items) != 1 || rec.Items[0].ContentID != movie2.ID {
		t.Fatalf("expected 1 recommended movie despite games present, got %+v", rec.Items)
	}
}
