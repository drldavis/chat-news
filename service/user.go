package service

import (
	"fmt"
	"math"

	"github.com/drldavis/chat-news/store"
	"github.com/drldavis/chat-news/types"
)

type UserService struct {
	userStore *store.UserStore
}

func NewUserService(userStore *store.UserStore) *UserService {
	return &UserService{
		userStore: userStore,
	}
}

func (s *UserService) GetOrCreateUser(firebaseUserID, email string) (*types.User, error) {
	// Try to get existing user
	user, err := s.userStore.GetUserByFirebaseID(firebaseUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	// If user exists, return it
	if user != nil {
		return user, nil
	}
	
	// Create new user
	createReq := &types.CreateUserRequest{
		FirebaseUserID: firebaseUserID,
		Email:          email,
	}
	
	newUser, err := s.userStore.CreateUser(createReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	
	return newUser, nil
}

func (s *UserService) UpdatePreferences(userID string, preferences []float32) error {
	if len(preferences) != 1536 {
		return fmt.Errorf("preferences vector must be 1536 dimensions, got %d", len(preferences))
	}
	
	return s.userStore.UpdatePreferences(userID, preferences)
}

func (s *UserService) CompleteOnboarding(userID string, selectedTopics []string) error {
	// Get topic embeddings
	topics, err := s.userStore.GetTopics()
	if err != nil {
		return fmt.Errorf("failed to get topics: %w", err)
	}
	
	// Find selected topics and average their embeddings
	var selectedEmbeddings []types.Vector
	topicMap := make(map[string]types.Topic)
	for _, topic := range topics {
		topicMap[topic.ID] = topic
	}

	for _, topicID := range selectedTopics {
		if topic, exists := topicMap[topicID]; exists {
			selectedEmbeddings = append(selectedEmbeddings, topic.Embedding)
		}
	}
	
	if len(selectedEmbeddings) == 0 {
		return fmt.Errorf("no valid topics selected")
	}
	
	// Average the embeddings to create initial preference vector
	preferencesVector := s.averageEmbeddings(selectedEmbeddings)
	
	// Convert Vector to []float32 for store layer compatibility
	preferencesFloat32 := make([]float32, len(preferencesVector))
	for i, v := range preferencesVector {
		preferencesFloat32[i] = float32(v)
	}

	// Update user preferences
	err = s.userStore.UpdatePreferences(userID, preferencesFloat32)
	if err != nil {
		return fmt.Errorf("failed to update preferences: %w", err)
	}
	
	// Mark onboarding complete
	err = s.userStore.MarkOnboardingComplete(userID)
	if err != nil {
		return fmt.Errorf("failed to mark onboarding complete: %w", err)
	}
	
	return nil
}

func (s *UserService) GetTopics() ([]types.Topic, error) {
	return s.userStore.GetTopics()
}

func (s *UserService) UpdatePreferencesFromFeedback(userID string, articleEmbedding []float32, weight float32) error {
	// Get current user preferences
	user, err := s.userStore.GetUserByFirebaseID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	
	if user == nil {
		return fmt.Errorf("user not found")
	}
	
	// If user has no preferences yet, use the article embedding as starting point
	if len(user.PreferencesVector) == 0 {
		return s.userStore.UpdatePreferences(user.ID, articleEmbedding)
	}
	
	// Apply weighted moving average
	// newPrefs = (1 - weight) * oldPrefs + weight * articleEmbedding
	newPreferencesVector := make(types.Vector, len(user.PreferencesVector))
	for i := range user.PreferencesVector {
		newPreferencesVector[i] = (1-float64(weight))*float64(user.PreferencesVector[i]) + float64(weight)*float64(articleEmbedding[i])
	}

	// Normalize the vector (optional, but can help maintain consistency)
	normalizedVector := s.normalizeVector(newPreferencesVector)

	// Convert Vector to []float32 for store layer compatibility
	newPreferences := make([]float32, len(normalizedVector))
	for i, v := range normalizedVector {
		newPreferences[i] = float32(v)
	}

	return s.userStore.UpdatePreferences(user.ID, newPreferences)
}

// averageEmbeddings computes the average of multiple embedding vectors
func (s *UserService) averageEmbeddings(embeddings []types.Vector) types.Vector {
	if len(embeddings) == 0 {
		return nil
	}

	dimensions := len(embeddings[0])
	result := make(types.Vector, dimensions)

	// Sum all embeddings
	for _, embedding := range embeddings {
		for i, value := range embedding {
			result[i] += value
		}
	}

	// Divide by count to get average
	count := float64(len(embeddings))
	for i := range result {
		result[i] /= count
	}

	return s.normalizeVector(result)
}

// normalizeVector normalizes a vector to unit length
func (s *UserService) normalizeVector(vector types.Vector) types.Vector {
	var magnitude float64

	// Calculate magnitude
	for _, value := range vector {
		magnitude += value * value
	}

	if magnitude == 0 {
		return vector // Avoid division by zero
	}

	magnitude = 1.0 / math.Sqrt(magnitude) // proper normalization: 1/sqrt(sum_of_squares)

	// Normalize
	result := make(types.Vector, len(vector))
	for i, value := range vector {
		result[i] = value * magnitude
	}

	return result
}

// Auth-related methods
func (s *UserService) SignIn(firebaseToken, email string) (*types.User, error) {
	// TODO: Validate Firebase token with Firebase Admin SDK
	// For now, extract user ID from token (this is mocked)
	
	// Get or create user in our database
	user, err := s.GetOrCreateUser(firebaseToken, email)
	if err != nil {
		return nil, fmt.Errorf("failed to sign in user: %w", err)
	}
	
	return user, nil
}

func (s *UserService) SignUp(firebaseToken, email string) (*types.User, error) {
	// Create user in our database
	user, err := s.GetOrCreateUser(firebaseToken, email)
	if err != nil {
		return nil, fmt.Errorf("failed to sign up user: %w", err)
	}
	
	return user, nil
}

func (s *UserService) SignOut(userID string) error {
	// Any server-side cleanup for sign out
	// Firebase handles token invalidation on the frontend
	// We could update last_active timestamp or other cleanup here
	return nil
}