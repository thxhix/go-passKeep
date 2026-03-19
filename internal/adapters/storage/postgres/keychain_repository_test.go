package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/thxhix/passKeep/internal/domain/keychain"
)

func setupMockRepo(t *testing.T) (*KeychainRepository, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	repo := NewKeychainRepository(db)

	closeFunc := func() {
		_ = db.Close()
	}

	return repo, mock, closeFunc
}

func TestAddKey(t *testing.T) {
	repo, mock, closeFunc := setupMockRepo(t)
	defer closeFunc()

	mock.ExpectExec("INSERT INTO keychain").
		WithArgs(sqlmock.AnyArg(), int64(1), keychain.KeyText, "title", []byte("data"), []byte("nonce")).
		WillReturnResult(sqlmock.NewResult(1, 1))

	id, err := repo.AddKey(context.Background(), 1, keychain.KeyText, "title", []byte("data"), []byte("nonce"))
	require.NoError(t, err)
	_, err = uuid.Parse(id)
	require.NoError(t, err)
}

func TestDeleteKey(t *testing.T) {
	repo, mock, closeFunc := setupMockRepo(t)
	defer closeFunc()

	mock.ExpectExec("UPDATE keychain SET soft_deleted = true").
		WithArgs(int64(1), "uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.DeleteKey(context.Background(), 1, "uuid-1")
	require.NoError(t, err)

	// simulate no rows affected
	mock.ExpectExec("UPDATE keychain SET soft_deleted = true").
		WithArgs(int64(1), "uuid-2").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.DeleteKey(context.Background(), 1, "uuid-2")
	require.Equal(t, sql.ErrNoRows, err)
}

func TestGetUserKeys(t *testing.T) {
	repo, mock, closeFunc := setupMockRepo(t)
	defer closeFunc()

	temp_uuid := uuid.New()

	columns := []string{"id", "key_uuid", "user_id", "type", "title", "created_at", "updated_at"}
	mock.ExpectQuery("SELECT id, key_uuid, user_id, type, title, created_at, updated_at FROM keychain").
		WithArgs(int64(1), nil).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, temp_uuid.String(), 1, keychain.KeyText, "title1", time.Now(), time.Now()),
		)

	keys, err := repo.GetUserKeys(context.Background(), 1, nil)
	require.NoError(t, err)
	require.Len(t, keys, 1)
}

func TestGetUserKey(t *testing.T) {
	repo, mock, closeFunc := setupMockRepo(t)
	defer closeFunc()

	temp_uuid := uuid.New()

	columns := []string{"id", "key_uuid", "user_id", "type", "title", "data", "nonce", "created_at", "updated_at"}
	mock.ExpectQuery("SELECT id, key_uuid, user_id, type, title, data, nonce, created_at, updated_at FROM keychain").
		WithArgs(temp_uuid, int64(1)).
		WillReturnRows(sqlmock.NewRows(columns).
			AddRow(1, temp_uuid, 1, keychain.KeyText, "title1", []byte("data"), []byte("nonce"), time.Now(), time.Now()),
		)

	key, err := repo.GetUserKey(context.Background(), 1, temp_uuid.String())
	require.NoError(t, err)
	require.Equal(t, temp_uuid, key.KeyUUID)
}
