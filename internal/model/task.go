package model

import (
	"context"
	cmclient "github.com/fabxu/lib/client"
	"gorm.io/gorm"
)

const (
	TaskColumnMessage   = "message"
	TaskColumnStatus    = "status"
	TaskColumnStartTime = "start_time"
	TaskColumnDuration  = "duration"
	TaskColumnCluster   = "cluster"
	TaskColumnInstance  = "instance"
)

type TaskUpdateParam struct {
	Status    *int
	StartTime *int64
	Duration  *int32
	Message   *string
	Cluster   *string
	Instance  *string
	// 产物上传
}

type TaskModel interface {
	UpdateTask(ctx context.Context, taskID string, param *TaskUpdateParam) error
}

type taskModelImpl struct {
	db *gorm.DB
}

func NewTaskModel() TaskModel {
	return &taskModelImpl{
		db: cmclient.SQLDB.DB,
	}
}

func (m *taskModelImpl) UpdateTask(ctx context.Context, taskID string, param *TaskUpdateParam) (err error) {
	updates := map[string]interface{}{}
	fillTaskUpdates(updates, param)

	tx := cmclient.SQLDB.Extract(ctx, m.db)
	res := tx.Table("tasks").Where("task_id = ?", taskID).Updates(updates)
	return res.Error

	//return nil
}

func fillTaskUpdates(updates map[string]interface{}, param *TaskUpdateParam) {
	if param.Status != nil {
		updates[TaskColumnStatus] = *param.Status
	}
	if param.StartTime != nil {
		updates[TaskColumnStartTime] = *param.StartTime
	}
	if param.Duration != nil {
		updates[TaskColumnDuration] = *param.Duration
	}
	if param.Message != nil {
		updates[TaskColumnMessage] = *param.Message
	}

	if param.Cluster != nil {
		updates[TaskColumnCluster] = *param.Cluster
	}
	if param.Instance != nil {
		updates[TaskColumnInstance] = *param.Instance
	}
}
