package handler

import (
	"context"
	"errors"
	"testing"

	"github.com/drldavis/chat-news/config"
	"google.golang.org/api/idtoken"
)

type fakeTokenValidator struct {
	t                *testing.T
	expectedAudience string
	payload          *idtoken.Payload
	err              error
}

func (f *fakeTokenValidator) validate(_ context.Context, _ string, audience string) (*idtoken.Payload, error) {
	if f.expectedAudience != "" && audience != f.expectedAudience {
		f.t.Fatalf("unexpected audience: got %q, want %q", audience, f.expectedAudience)
	}
	if f.err != nil {
		return nil, f.err
	}
	return f.payload, nil
}

func TestValidateGoogleOIDCToken(t *testing.T) {
	const schedulerEmail = "chatnews-scheduler-dev@chat-news-dev-473721.iam.gserviceaccount.com"

	tests := []struct {
		name      string
		payload   *idtoken.Payload
		err       error
		audience  string
		wantValid bool
	}{
		{
			name: "valid token",
			payload: &idtoken.Payload{
				Issuer: "https://accounts.google.com",
				Claims: map[string]interface{}{
					"email":          schedulerEmail,
					"email_verified": true,
				},
			},
			audience:  "https://chatnews-dev-agemiehrxa-uc.a.run.app",
			wantValid: true,
		},
		{
			name: "invalid issuer",
			payload: &idtoken.Payload{
				Issuer: "https://example.com",
				Claims: map[string]interface{}{
					"email": schedulerEmail,
				},
			},
			audience:  "https://chatnews-dev-agemiehrxa-uc.a.run.app",
			wantValid: false,
		},
		{
			name: "missing email claim",
			payload: &idtoken.Payload{
				Issuer: "https://accounts.google.com",
				Claims: map[string]interface{}{},
			},
			audience:  "https://chatnews-dev-agemiehrxa-uc.a.run.app",
			wantValid: false,
		},
		{
			name: "email mismatch",
			payload: &idtoken.Payload{
				Issuer: "https://accounts.google.com",
				Claims: map[string]interface{}{
					"email": "other@project.iam.gserviceaccount.com",
				},
			},
			audience:  "https://chatnews-dev-agemiehrxa-uc.a.run.app",
			wantValid: false,
		},
		{
			name:      "validator error",
			err:       errors.New("boom"),
			audience:  "https://chatnews-dev-agemiehrxa-uc.a.run.app",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeTokenValidator{
				t:                t,
				expectedAudience: tt.audience,
				payload:          tt.payload,
				err:              tt.err,
			}

			h := &IngestHandler{
				schedulerServiceEmail: schedulerEmail,
				config:                &config.Config{},
				validateIDToken:       fake.validate,
			}

			got := h.validateGoogleOIDCToken(context.Background(), "token", tt.audience)
			if got != tt.wantValid {
				t.Fatalf("validateGoogleOIDCToken() = %v, want %v", got, tt.wantValid)
			}
		})
	}
}
