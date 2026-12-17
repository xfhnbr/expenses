package coreService

import (
	"errors"

	"gotest.tools/v3/assert"
)

func (s *CoreServiceSuite) TestRegisterUserSuccess() {
	s.storage.EXPECT().RegisterUser(s.ctx, int64(1)).Return(true, nil)

	created, err := s.coreService.RegisterUser(s.ctx, 1)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), created)
}

func (s *CoreServiceSuite) TestRegisterUserStorageError() {
	wantErr := errors.New("db error")
	s.storage.EXPECT().RegisterUser(s.ctx, int64(1)).Return(false, wantErr)

	_, err := s.coreService.RegisterUser(s.ctx, 1)

	assert.ErrorIs(s.T(), err, wantErr)
}
