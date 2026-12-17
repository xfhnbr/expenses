package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

func (c *CoreClient) RegisterUser(ctx context.Context, userID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.coreAPI.RegisterUser(ctx, &core_api.RegisterUserRequest{UserId: userID})
	if err != nil {
		return false, errors.Wrap(err, "client/register user")
	}
	return resp.Created, nil
}
