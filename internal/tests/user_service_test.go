package tests

import (
	"errors"
	"testing"

	"crudExample/internal/application"
	"crudExample/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestCreateUser(t *testing.T) {
	repo := new(UserRepoMock)
	service := application.NewUserService(repo)

	user := domain.User{ID: "1", Name: "Juan"}

	repo.On("Create", user).Return(nil)

	err := service.Create(user)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestGetUser_NotFound(t *testing.T) {
	repo := new(UserRepoMock)
	service := application.NewUserService(repo)

	repo.On("GetByID", "99").
		Return(domain.User{}, errors.New("not found"))

	_, err := service.Get("99")

	assert.Error(t, err)
}

func TestGetUser_Success(t *testing.T) {
	repo := new(UserRepoMock)
	service := application.NewUserService(repo)

	repo.On("GetByID", "99").
		Return(domain.User{ID: "99"}, nil).
		Once()
	_, err := service.Get("99")

	assert.NoError(t, err)
}

func TestUpdateUser(t *testing.T) {
	repo := new(UserRepoMock)
	service := application.NewUserService(repo)

	user := domain.User{ID: "99"}
	repo.On("Update", user).Return(nil)

	err := service.Update(user)

	assert.NoError(t, err)
}

func TestDeleteUser(t *testing.T) {
	repo := new(UserRepoMock)
	service := application.NewUserService(repo)

	user := domain.User{ID: "99"}
	repo.On("Delete", user.ID).Return(nil)

	err := service.Delete(user.ID)

	assert.NoError(t, err)
}
