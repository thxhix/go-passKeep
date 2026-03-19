package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/thxhix/passKeep/internal/domain/token"
)

func setupTokensRepo(t *testing.T) (*TokensRepository, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	repo := NewTokensRepository(db)
	closeFunc := func() { _ = db.Close() }
	return repo, mock, closeFunc
}

func TestCreate(t *testing.T) {
	repo, mock, closeFunc := setupTokensRepo(t)
	defer closeFunc()

	jti := uuid.New()
	mock.ExpectExec("INSERT INTO auth_refresh_tokens").
		WithArgs(int64(1), jti, "hash", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.Create(context.Background(), 1, jti, "hash", time.Now(), time.Now().Add(time.Hour))
	require.NoError(t, err)
}

func TestGetByJTI(t *testing.T) {
	repo, mock, closeFunc := setupTokensRepo(t)
	defer closeFunc()

	jti := uuid.New()
	mock.ExpectQuery("SELECT jti, user_id, token_hash, issued_at, expires_at, replaced_by FROM auth_refresh_tokens").
		WithArgs(jti).
		WillReturnRows(sqlmock.NewRows([]string{"jti", "user_id", "token_hash", "issued_at", "expires_at", "replaced_by"}).
			AddRow(jti, 1, "hash", time.Now(), time.Now().Add(time.Hour), nil),
		)

	rt, err := repo.GetByJTI(context.Background(), jti)
	require.NoError(t, err)
	require.Equal(t, jti, rt.JTI)

	// simulate no rows
	mock.ExpectQuery("SELECT jti, user_id, token_hash, issued_at, expires_at, replaced_by FROM auth_refresh_tokens").
		WithArgs(jti).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetByJTI(context.Background(), jti)
	require.True(t, errors.Is(err, token.ErrTokenDoesntExistsByJTI))
}

func TestRotate(t *testing.T) {
	repo, mock, closeFunc := setupTokensRepo(t)
	defer closeFunc()

	oldJTI := uuid.New()
	newJTI := uuid.New()

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE auth_refresh_tokens SET replaced_by").
		WithArgs(newJTI, oldJTI, int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO auth_refresh_tokens").
		WithArgs(int64(1), newJTI, "hash", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.Rotate(context.Background(), 1, oldJTI, newJTI, "hash", time.Now(), time.Now().Add(time.Hour))
	require.NoError(t, err)

	// simulate RowsAffected != 1
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE auth_refresh_tokens SET replaced_by").
		WithArgs(newJTI, oldJTI, int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	err = repo.Rotate(context.Background(), 1, oldJTI, newJTI, "hash", time.Now(), time.Now().Add(time.Hour))
	require.Equal(t, token.ErrTokenAlreadyRotatedOrExpired, err)
}
