package store

import (
	"sync"

	"yesterday-news/backend/model"
)

type NewsStore struct {
	mu       sync.RWMutex
	newsList []model.News
}

func NewNewsStore(initialNews []model.News) *NewsStore {
	newsCopy := make([]model.News, len(initialNews))
	copy(newsCopy, initialNews)

	return &NewsStore{
		newsList: newsCopy,
	}
}

func (s *NewsStore) GetAll() []model.News {
	s.mu.RLock()
	defer s.mu.RUnlock()

	newsCopy := make([]model.News, len(s.newsList))
	copy(newsCopy, s.newsList)

	return newsCopy
}

func (s *NewsStore) ReplaceAll(newNews []model.News) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.newsList = make([]model.News, len(newNews))
	copy(s.newsList, newNews)
}
