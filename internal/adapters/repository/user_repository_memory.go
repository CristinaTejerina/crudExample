package repository

import (
	"errors"
	"sync"

	"crudExample/internal/domain"
)

type UserRepositoryMemory struct {
	mu    sync.RWMutex
	store map[string]domain.User
}

func NewUserRepositoryMemory() *UserRepositoryMemory {
	return &UserRepositoryMemory{
		store: make(map[string]domain.User),
	}
}

func (r *UserRepositoryMemory) Create(u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.store[u.ID]; exists {
		return errors.New("user already exists")
	}

	r.store[u.ID] = u
	return nil
}

func (r *UserRepositoryMemory) GetByID(id string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.store[id]
	if !ok {
		return domain.User{}, errors.New("user not found")
	}
	return u, nil
}

func (r *UserRepositoryMemory) Update(u domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.store[u.ID]; !ok {
		return errors.New("user not found")
	}

	r.store[u.ID] = u
	return nil
}

func (r *UserRepositoryMemory) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.store[id]; !ok {
		return errors.New("user not found")
	}

	delete(r.store, id)
	return nil
}
