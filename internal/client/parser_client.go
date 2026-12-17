package client

import (
	"github.com/xfhnbr/expenses/internal/pb/parser_api"
)

type ParserClient struct {
	parserAPI parser_api.ParserServiceClient
}

func NewParserClient(parserAPI parser_api.ParserServiceClient) *ParserClient {
	return &ParserClient{
		parserAPI: parserAPI,
	}
}
