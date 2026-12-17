package coreService

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/xfhnbr/expenses/internal/services/coreService/mocks"
)

type CoreServiceSuite struct {
	suite.Suite
	ctx         context.Context
	storage     *mocks.CoreStorage
	coreService *CoreService
}

func (s *CoreServiceSuite) SetupTest() {
	s.storage = mocks.NewCoreStorage(s.T())
	s.ctx = context.Background()
	s.coreService = NewCoreService(s.ctx, s.storage, 1, 50, 0, 1000000)
}

func TestCoreServiceSuite(t *testing.T) {
	suite.Run(t, new(CoreServiceSuite))
}
