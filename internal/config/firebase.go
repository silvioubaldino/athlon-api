package config

import (
	"context"
	"fmt"
	"log/slog"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
)

// NewFirebaseApp initializes a Firebase Auth client using Application Default Credentials (ADC).
// On Cloud Run, ADC is provided automatically by the service account.
// For local development, set GOOGLE_APPLICATION_CREDENTIALS to the path of a service account JSON.
func NewFirebaseApp(ctx context.Context, projectID string) (*auth.Client, error) {
	app, err := firebase.NewApp(ctx, &firebase.Config{
		ProjectID: projectID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase app: %w", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get Firebase Auth client: %w", err)
	}

	slog.Info("Firebase Auth client initialized", "project_id", projectID)
	return client, nil
}
