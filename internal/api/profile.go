package api

import (
	"context"
	"encoding/json"
	"net/http"
)

// Profile preserves optional fields returned according to the token's permissions.
type Profile map[string]json.RawMessage

func (c *Client) GetProfile(ctx context.Context) (Profile, error) {
	var profile Profile
	status, err := c.DoJSON(ctx, http.MethodGet, "v1/me", nil, nil, &profile)
	if status != 0 && status != http.StatusOK {
		return nil, HTTPError(status)
	}
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, ErrInvalidResponse
	}
	return profile, nil
}
