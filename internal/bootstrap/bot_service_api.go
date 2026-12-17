package bootstrap

import (
	server "github.com/xfhnbr/expenses/internal/api/bot_service_api"
	"github.com/xfhnbr/expenses/internal/services/botService"
)

func InitBotServiceAPI(botService *botService.BotService) *server.BotServiceAPI {
	return server.NewBotServiceAPI(botService)
}
