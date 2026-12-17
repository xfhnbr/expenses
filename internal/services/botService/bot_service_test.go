package botService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/xfhnbr/expenses/internal/services/botService/mocks"
)

type BotServiceSuite struct {
	suite.Suite
	ctx              context.Context
	parserClient     *mocks.ParserClient
	coreClient       *mocks.CoreClient
	spendingProducer *mocks.SpendingProducer
	botService       *BotService
}

func (s *BotServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.parserClient = mocks.NewParserClient(s.T())
	s.coreClient = mocks.NewCoreClient(s.T())
	s.spendingProducer = mocks.NewSpendingProducer(s.T())
	s.botService = NewBotService(s.parserClient, s.coreClient, s.spendingProducer, 100, 1, 50, 0, 1000000)
}

func TestBotServiceSuite(t *testing.T) {
	suite.Run(t, new(BotServiceSuite))
}
