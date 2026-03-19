package keyring

import (
	"github.com/thxhix/passKeep/internal/client/token"
	"github.com/thxhix/passKeep/internal/mocks"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeyringSystem_SaveLoadDeleteTokens(t *testing.T) {
	mock := &mocks.MockKeyring{Store: make(map[string]string)}

	tokens := token.Tokens{Access: "access1234", Refresh: "refresh123"}

	// Save
	err := mock.SaveTokens(tokens)
	require.NoError(t, err)
	require.Equal(t, "{\"access\":\"access1234\",\"refresh\":\"refresh123\"}", mock.Store["tokens"])

	// Load
	loaded, err := mock.LoadTokens()
	require.NoError(t, err)
	require.Equal(t, tokens, loaded)

	// Delete
	err = mock.DeleteTokens()
	require.NoError(t, err)
	require.Empty(t, mock.Store)
}

func TestKeyringSystem_LoadTokens_NotFound(t *testing.T) {
	mock := &mocks.MockKeyring{Store: make(map[string]string)}

	loaded, err := mock.LoadTokens()
	require.NoError(t, err)
	require.Equal(t, token.Tokens{}, loaded)
}

func TestKeyringSystem_LoadTokens_InvalidJSON(t *testing.T) {
	mock := &mocks.MockKeyring{Store: map[string]string{"tokens": "invalid"}}

	_, err := mock.LoadTokens()
	require.Error(t, err)
	require.Equal(t, "invalid json", err.Error())
}
