package parser_service_api

import (
	"context"

	"github.com/xfhnbr/expenses/internal/models"
	"github.com/xfhnbr/expenses/internal/pb/parser_api"
)

type parserService interface {
	Classify(ctx context.Context, userID int64, text string) (*models.ClassifyResult, error)
}

type ParserServiceAPI struct {
	parser_api.UnimplementedParserServiceServer
	parserService parserService
}

func NewParserServiceAPI(parserService parserService) *ParserServiceAPI {
	return &ParserServiceAPI{
		parserService: parserService,
	}
}
