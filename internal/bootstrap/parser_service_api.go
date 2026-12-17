package bootstrap

import (
	server "github.com/xfhnbr/expenses/internal/api/parser_service_api"
	"github.com/xfhnbr/expenses/internal/services/parserService"
)

func InitParserServiceAPI(parserService *parserService.ParserService) *server.ParserServiceAPI {
	return server.NewParserServiceAPI(parserService)
}
