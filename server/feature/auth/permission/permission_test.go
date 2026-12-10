package permission

import (
	"testing"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/stretchr/testify/assert"
)

func TestHas(t *testing.T) {
	// Admin has every permission
	assert.True(t, Has(entity.PERM_ADMIN, entity.PERM_ADMIN))
	assert.True(t, Has(entity.PERM_ADMIN, entity.PERM_REQUEST_CONTENT))
	assert.True(t, Has(entity.PERM_ADMIN, entity.PERM_REQUEST_CONTENT_AUTO_APPROVE))

	// Regular user with no extra permissions
	assert.False(t, Has(entity.PERM_NONE, entity.PERM_ADMIN))
	assert.False(t, Has(entity.PERM_NONE, entity.PERM_REQUEST_CONTENT))

	// User with specific bitmask permissions
	perms := entity.PERM_REQUEST_CONTENT | entity.PERM_REQUEST_CONTENT_AUTO_APPROVE
	assert.True(t, Has(perms, entity.PERM_REQUEST_CONTENT))
	assert.True(t, Has(perms, entity.PERM_REQUEST_CONTENT_AUTO_APPROVE))
	assert.False(t, Has(perms, entity.PERM_ADMIN))
}
