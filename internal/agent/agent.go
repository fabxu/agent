package agent

import (
	"context"
	"fmt"
	"github.com/fabxu/agent/internal/agent/helper"
	"github.com/fabxu/agent/internal/agent/worker"
	"github.com/fabxu/agent/internal/lib/constant"
	"github.com/fabxu/agent/internal/model"
	cmconfig "github.com/fabxu/lib/config"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// 拿到就直接ack 吧，失败了
type Watcher struct {
	*baseService
	IdleNum   atomic.Int32
	eventChan chan *helper.StatusEvent
	workers   map[string]*worker.Worker
	workersMu sync.Mutex
}

func NewWatcher() (*Watcher, error) {
	w := Watcher{
		baseService: NewBase(),
		IdleNum:     atomic.Int32{},
		eventChan:   make(chan *helper.StatusEvent, 1),
		workers:     map[string]*worker.Worker{},
		workersMu:   sync.Mutex{},
	}

	w.IdleNum.Add(cmconfig.Global().GetInt32(constant.CfgIdleWorkerNum))
	return &w, nil
}

func (w *Watcher) Run(ctx context.Context) error {
	// 监听任务stream
	// 监听取消任务 stream
	go w.handleTaskEvent(ctx)

	helper.ContextDelayLoop(ctx, time.Second*3, func() (goon bool) {
		var err error
		if err = w.processTaskQueue(ctx); err != nil {
			slog.Error("process task error", slog.String("err", err.Error()))
			return false
		}

		if err = w.processCancelQueue(ctx); err != nil {
			slog.Error("process queue error", slog.String("err", err.Error()))
			return false
		}
		return true
	})

	w.WaitAllTaskComplete(ctx)
	return ctx.Err()
}

func (w *Watcher) processTaskQueue(ctx context.Context) error {
	idleNum := w.IdleNum.Load()

	consumerName := fmt.Sprintf("worker-%d", os.Getpid())
	tasks, err := helper.ListenForStreamMessages(ctx, constant.StreamTask, constant.RedisStreamTaskGroup, consumerName, idleNum)
	if err != nil {
		return err
	}
	slog.Info("fetch task", slog.Int("idle", int(idleNum)), slog.Int("received", len(tasks)))

	w.IdleNum.Add(-int32(len(tasks)))
	for _, task := range tasks {
		go w.executeTask(ctx, task)
		w.updateTaskAssign(ctx, task.TaskID)
	}

	return nil
}

func (w *Watcher) executeTask(ctx context.Context, task *helper.Task) {

	defer w.IdleNum.Add(1)
	//defer  删除output
	logger := slog.With(
		slog.String("task.TaskID", task.TaskID),
	)
	logger.Info("start")

	worker, err := worker.NewWorker(ctx, task, w.eventChan, logger)
	if err != nil {
		logger.Error("create worker error", slog.String("err", err.Error()))
		return
	}

	w.addWorker(worker)
	defer w.removeWorker(task.TaskID)

	err = worker.ExecuteTask(ctx)
	if err != nil {
		logger.Error("execute task error", slog.String("err", err.Error()))
	} else {
		logger.Info("execute task success")
	}
}

func (w *Watcher) WaitAllTaskComplete(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second * 1):
			if w.IdleNum.Load() == cmconfig.Global().GetInt32(constant.CfgIdleWorkerNum) {
				return
			}
		}
	}
}

func (w *Watcher) processCancelQueue(ctx context.Context) error {
	consumerName := fmt.Sprintf("worker-%d", os.Getpid())
	consumerGroup := fmt.Sprintf(constant.RedisStreamCancelGroup, os.Getpid())

	tasks, err := helper.ListenForStreamMessages(ctx, constant.StreamCancel, consumerGroup, consumerName, 1)
	if err != nil {
		return err
	}
	slog.Info("fetch cancel task", slog.Int("received", len(tasks)), slog.Int("workers", len(w.workers)))
	for _, task := range tasks {
		if worker, ok := w.workers[task.TaskID]; ok {
			slog.Info("cancel task execute", slog.String("taskID", task.TaskID))
			worker.Cancel(ctx)
			// cancel 结束需要去掉map
			w.eventChan <- &helper.StatusEvent{
				TaskID: task.TaskID,
				Status: constant.StatusJobPaused,
			}
		}
	}

	return nil
}

func (w *Watcher) updateTaskAssign(ctx context.Context, taskID string) {
	cluster := cmconfig.Global().GetString(constant.CfgCluster)
	instance := os.Getenv(constant.CfgInstance)
	param := &model.TaskUpdateParam{
		Cluster:  &cluster,
		Instance: &instance,
	}
	err := w.taskModel.UpdateTask(ctx, taskID, param)
	if err != nil {
		slog.Error("update task assign error,taskID:", taskID, err.Error())
	}
}

func (w *Watcher) handleTaskEvent(ctx context.Context) {
	defer close(w.eventChan)
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-w.eventChan:
			if !ok {
				return
			}

			param := &model.TaskUpdateParam{
				Status:  &event.Status,
				Message: &event.Message,
			}

			if event.Status == constant.StatusJobRunning {
				param.StartTime = &event.StartTime
			}

			if event.Status == constant.StatusJobSucceed {
				param.Duration = &event.Duration
				// 上传地址
			}

			err := w.taskModel.UpdateTask(ctx, event.TaskID, param)
			if err != nil {
				slog.Info("update task error:", slog.String("err", err.Error()))
			}
		}
	}
}

func (w *Watcher) addWorker(worker *worker.Worker) {
	w.workersMu.Lock()
	defer w.workersMu.Unlock()
	w.workers[worker.TaskID] = worker
}

func (w *Watcher) removeWorker(taskID string) {
	w.workersMu.Lock()
	defer w.workersMu.Unlock()
	delete(w.workers, taskID)
}

func Run() error {
	var err error
	watcher, err := NewWatcher()
	if err != nil {
		return err
	}
	slog.Info("agent watch success!")
	if err = watcher.Run(context.Background()); err != nil {
		return fmt.Errorf("watcher run failed: %v", err)
	}

	// 清理垃圾
	return nil
}
