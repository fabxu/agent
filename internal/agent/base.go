package agent

import (
	"github.com/fabxu/agent/internal/model"
)

type baseService struct {
	taskModel model.TaskModel
}

func NewBase() *baseService {
	return &baseService{
		taskModel: model.NewTaskModel(),
	}
}
