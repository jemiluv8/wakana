package mocks

import (
	"time"

	"github.com/muety/wakapi/models"
	summarytypes "github.com/muety/wakapi/types"
	"github.com/stretchr/testify/mock"
)

type DurationServiceMock struct {
	mock.Mock
}

func (m *DurationServiceMock) Get(from, to time.Time, user *models.User, filters *models.Filters, options summarytypes.DurationOptions) (models.Durations, error) {
	args := m.Called(from, to, user, filters, options)
	durations, _ := args.Get(0).(models.Durations)
	return durations, args.Error(1)
}

func (m *DurationServiceMock) GetIntervalTotal(from time.Time, to time.Time, user *models.User) (time.Duration, error) {
	args := m.Called(from, to, user)
	return args.Get(0).(time.Duration), args.Error(1)
}
