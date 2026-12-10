package follow

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupFollowTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&entity.User{}, &entity.Follow{}, &entity.Content{}, &entity.Watched{}))
	return db
}

func boolPtr(v bool) *bool { return &v }

func TestFollowUnfollowAndPrivateFiltering(t *testing.T) {
	db := setupFollowTestDB(t)
	s := NewService(db)

	u1 := entity.User{Username: "alice", Private: boolPtr(false), PrivateThoughts: boolPtr(false)}
	u2 := entity.User{Username: "bob", Private: boolPtr(false), PrivateThoughts: boolPtr(false)}
	u3 := entity.User{Username: "charlie", Private: boolPtr(true), PrivateThoughts: boolPtr(false)}
	require.NoError(t, db.Create(&u1).Error)
	require.NoError(t, db.Create(&u2).Error)
	require.NoError(t, db.Create(&u3).Error)

	// Follow public user
	fp, err := s.FollowUser(u1.ID, u2.ID)
	require.NoError(t, err)
	assert.Equal(t, "bob", fp.FollowedUser.Username)

	// Follow private user directly in DB to simulate a user turning private later
	require.NoError(t, db.Create(&entity.Follow{UserID: u1.ID, FollowedUserID: u3.ID}).Error)

	// GetFollows must only return public followed users
	follows, err := s.GetFollows(u1.ID)
	require.NoError(t, err)
	require.Len(t, follows, 1)
	assert.Equal(t, "bob", follows[0].FollowedUser.Username)

	// Unfollow
	ok, err := s.UnfollowUser(u1.ID, u2.ID)
	require.NoError(t, err)
	assert.True(t, ok)

	follows, err = s.GetFollows(u1.ID)
	require.NoError(t, err)
	assert.Empty(t, follows)
}

func TestGetFollowsThoughts(t *testing.T) {
	db := setupFollowTestDB(t)
	s := NewService(db)

	u1 := entity.User{Username: "alice", Private: boolPtr(false), PrivateThoughts: boolPtr(false)}
	u2 := entity.User{Username: "bob", Private: boolPtr(false), PrivateThoughts: boolPtr(false)}
	u3 := entity.User{Username: "dave", Private: boolPtr(false), PrivateThoughts: boolPtr(true)}
	require.NoError(t, db.Create(&u1).Error)
	require.NoError(t, db.Create(&u2).Error)
	require.NoError(t, db.Create(&u3).Error)

	require.NoError(t, db.Create(&entity.Follow{UserID: u1.ID, FollowedUserID: u2.ID}).Error)
	require.NoError(t, db.Create(&entity.Follow{UserID: u1.ID, FollowedUserID: u3.ID}).Error)

	movie := entity.Content{TmdbID: 550, Type: entity.MOVIE, Title: "Fight Club"}
	require.NoError(t, db.Create(&movie).Error)

	require.NoError(t, db.Create(&entity.Watched{
		UserID:    u2.ID,
		ContentID: &movie.ID,
		Status:    entity.FINISHED,
		Rating:    9.0,
		Thoughts:  "Classic!",
	}).Error)
	require.NoError(t, db.Create(&entity.Watched{
		UserID:    u3.ID,
		ContentID: &movie.ID,
		Status:    entity.FINISHED,
		Rating:    8.0,
		Thoughts:  "Secret thoughts",
	}).Error)

	// Invalid media type returns error
	_, err := s.GetFollowsThoughts(u1.ID, "podcast", "550")
	assert.Error(t, err)

	// Valid media type returns only non-private-thoughts followed users
	thoughts, err := s.GetFollowsThoughts(u1.ID, "movie", "550")
	require.NoError(t, err)
	require.Len(t, thoughts, 1)
	assert.Equal(t, "bob", thoughts[0].FollowedUser.Username)
	assert.Equal(t, "Classic!", thoughts[0].Thoughts)
	assert.Equal(t, 9.0, thoughts[0].Rating)

	// Non-existent content returns empty slice without error
	empty, err := s.GetFollowsThoughts(u1.ID, "movie", "999999")
	require.NoError(t, err)
	assert.Empty(t, empty)
}
