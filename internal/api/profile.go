package api

import (
	"context"
	"encoding/json"
	"net/http"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

// Profile preserves optional fields returned according to the token's permissions.
type Profile map[string]json.RawMessage

// GetProfile returns the account details available to the authenticated token.
func (c *Client) GetProfile(ctx context.Context) (Profile, error) {
	var profile Profile
	const route = "v1/me"
	status, err := c.DoJSON(ctx, http.MethodGet, route, route, nil, nil, &profile)

	if status != 0 && status != http.StatusOK {
		return nil, hypeerrors.HTTPError(status)
	}

	if err != nil {
		return nil, err
	}

	if profile == nil {
		return nil, hypeerrors.ErrInvalidResponse
	}

	return profile, nil
}
