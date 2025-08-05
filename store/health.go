package store

type HealthStore struct{}

func NewHealthStore() *HealthStore {
	return &HealthStore{}
}

func (s *HealthStore) CheckHealth() bool {
	return true
}