package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/thxhix/passKeep/internal/domain/user"
)

func setupUsersRepo(t *testing.T) (*UsersRepository, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	repo := NewUsersRepository(db)
	return repo, mock, func() { _ = db.Close() }
}

func TestCreate_Success(t *testing.T) {
	repo, mock, closeFunc := setupUsersRepo(t)
	defer closeFunc()

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("login1", "hash1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	id, err := repo.Create(context.Background(), "login1", "hash1")
	require.NoError(t, err)
	require.Equal(t, int64(1), id)
}

func TestCreate_DuplicateLogin(t *testing.T) {
	repo, mock, closeFunc := setupUsersRepo(t)
	defer closeFunc()

	pqErr := &pq.Error{Code: "23505"}
	mock.ExpectQuery("INSERT INTO users").
		WithArgs("login1", "hash1").
		WillReturnError(pqErr)

	id, err := repo.Create(context.Background(), "login1", "hash1")
	require.Equal(t, int64(0), id)
	require.Equal(t, user.ErrDuplicateLogin, err)
}

func TestCreate_OtherError(t *testing.T) {
	repo, mock, closeFunc := setupUsersRepo(t)
	defer closeFunc()

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("login1", "hash1").
		WillReturnError(errors.New("some error"))

	id, err := repo.Create(context.Background(), "login1", "hash1")
	require.Equal(t, int64(0), id)
	require.Error(t, err)
}

func TestGetByLogin_Success(t *testing.T) {
	repo, mock, closeFunc := setupUsersRepo(t)
	defer closeFunc()

	mock.ExpectQuery("SELECT id, login, password FROM users WHERE login = \\$1").
		WithArgs("login1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "login", "password"}).AddRow(1, "login1", "hash1"))

	u, err := repo.GetByLogin(context.Background(), "login1")
	require.NoError(t, err)
	require.Equal(t, "login1", u.Login)
	require.Equal(t, "hash1", u.PasswordHash)
}

func TestGetByLogin_NotFound(t *testing.T) {
	repo, mock, closeFunc := setupUsersRepo(t)
	defer closeFunc()

	mock.ExpectQuery("SELECT id, login, password FROM users WHERE login = \\$1").
		WithArgs("login2").
		WillReturnError(sql.ErrNoRows)

	u, err := repo.GetByLogin(context.Background(), "login2")
	require.Nil(t, u)
	require.Equal(t, user.ErrUserNotFound, err)
}

func TestGetByLogin_OtherError(t *testing.T) {
	repo, mock, closeFunc := setupUsersRepo(t)
	defer closeFunc()

	mock.ExpectQuery("SELECT id, login, password FROM users WHERE login = \\$1").
		WithArgs("login3").
		WillReturnError(errors.New("some error"))

	u, err := repo.GetByLogin(context.Background(), "login3")
	require.Nil(t, u)
	require.Error(t, err)
}
