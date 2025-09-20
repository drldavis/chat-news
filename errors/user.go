package errors

// PreferenceVectorRequiredError indicates that a user needs to complete onboarding
// to set up their preference vector before accessing personalized features
type PreferenceVectorRequiredError struct {
	UserID string
	Code   string
}

func (e PreferenceVectorRequiredError) Error() string {
	return "user preference vector required for personalized feed"
}

// NewPreferenceVectorRequiredError creates a new preference vector required error
func NewPreferenceVectorRequiredError(userID string) PreferenceVectorRequiredError {
	return PreferenceVectorRequiredError{
		UserID: userID,
		Code:   CodePreferenceVectorRequired,
	}
}

// UserNotFoundError indicates that a requested user does not exist
type UserNotFoundError struct {
	UserID string
	Code   string
}

func (e UserNotFoundError) Error() string {
	return "user not found"
}

func NewUserNotFoundError(userID string) UserNotFoundError {
	return UserNotFoundError{
		UserID: userID,
		Code:   CodeUserNotFound,
	}
}