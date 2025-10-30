package service

import (
	repositories "test_TJ/shared/core/repository"
	"test_TJ/shared/event/rabbitmq_event/publisher"
)

type BaseService struct {
	Repository repositories.IBaseRepository
	Publisher  *publisher.Publisher
}
