package service

type HealthService struct{}

type HealthStatus struct {
	Status string `json:"status"`
}

func NewHealthService() *HealthService {
	return &HealthService{}
}

func (s *HealthService) GetHealth() *HealthStatus {
	return &HealthStatus{Status: "healthy"}
}