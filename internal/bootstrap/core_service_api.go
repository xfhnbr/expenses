package bootstrap

import (
	server "github.com/xfhnbr/expenses/internal/api/core_service_api"
	"github.com/xfhnbr/expenses/internal/services/coreService"
)

func InitCoreServiceAPI(coreService *coreService.CoreService) *server.CoreServiceAPI {
	return server.NewCoreServiceAPI(coreService)
}
