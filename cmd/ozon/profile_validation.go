package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

func validateProfileCredentials(ctx context.Context, credentials profileCredentials, baseURL string) (*time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := ozon.NewClient(credentials.ClientID, credentials.APIKey, &ozon.ClientOptions{BaseURL: baseURL})
	response, err := client.Seller.RolesByToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not verify Client ID and API key: %w", err)
	}
	if response == nil || response.ExpiresAt == "" {
		return nil, errors.New("Ozon did not return an API key expiration time")
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, response.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("invalid API key expiration time from Ozon: %w", err)
	}
	if !time.Now().Before(expiresAt) {
		return nil, fmt.Errorf("API key expired at %s", expiresAt.Format(time.RFC3339))
	}
	return &expiresAt, nil
}
