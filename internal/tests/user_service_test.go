package tests

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"crudExample/internal/application"
	"crudExample/internal/domain"
)

type UserRepoMock struct {
	mock.Mock
}

func (m *UserRepoMock) Create(u domain.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *UserRepoMock) GetByID(id string) (domain.User, error) {
	args := m.Called(id)
	user, _ := args.Get(0).(domain.User)
	return user, args.Error(1)
}

func (m *UserRepoMock) Update(u domain.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *UserRepoMock) Delete(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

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
