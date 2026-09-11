package security_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/my-golang/internal/platform/security"
)

func TestHashPassword(t *testing.T) {
	t.Parallel()

	hash, err := security.HashPassword("Str0ngP@ssword!")

	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "Str0ngP@ssword!", hash)
}

func TestComparePassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		password  string
		compareTo string
		wantErr   bool
	}{
		{
			name:      "matching password",
			password:  "Str0ngP@ssword!",
			compareTo: "Str0ngP@ssword!",
			wantErr:   false,
		},
		{
			name:      "mismatched password",
			password:  "Str0ngP@ssword!",
			compareTo: "WrongPassword!",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			hash, err := security.HashPassword(tt.password)
			require.NoError(t, err)

			err = security.ComparePassword(hash, tt.compareTo)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
