package franchise

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCuratedFranchisesValid(t *testing.T) {
	assert.GreaterOrEqual(t, len(CuratedFranchises), 30)
	seen := make(map[string]bool)
	for _, f := range CuratedFranchises {
		assert.NotEmpty(t, f.ID)
		assert.False(t, seen[f.ID], "duplicate franchise id: %s", f.ID)
		seen[f.ID] = true
		assert.NotEmpty(t, f.Name)
		assert.NotEmpty(t, f.Items, "franchise %s has no items", f.ID)
		for _, item := range f.Items {
			assert.Greater(t, item.TmdbID, 0, "invalid tmdbId in %s", f.ID)
			assert.Contains(t, []string{"movie", "tv"}, item.Type)
		}
	}
}
