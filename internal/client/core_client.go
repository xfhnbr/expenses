package client

import (
	"github.com/xfhnbr/expenses/internal/pb/core_api"
)

type CoreClient struct {
	coreAPI core_api.CoreServiceClient
}

func NewCoreClient(coreAPI core_api.CoreServiceClient) *CoreClient {
	return &CoreClient{
		coreAPI: coreAPI,
	}
}
