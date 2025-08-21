package worker

import (
	"context"
	"fmt"
	"github.com/fabxu/agent/internal/agent/helper"
	"github.com/fabxu/agent/internal/lib/constant"
	cmconfig "github.com/fabxu/lib/config"
	"log/slog"
	"os"
	"runtime/debug"
)

type Worker struct {
	*helper.Task
	WorkDir    string
	eventChan  <-chan *helper.StatusEvent
	logger     *slog.Logger
	execCancel context.CancelFunc
}

func NewWorker(ctx context.Context, task *helper.Task, eventChan <-chan *helper.StatusEvent, logger *slog.Logger) (*Worker, error) {

	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	worker := &Worker{
		WorkDir:   dir,
		Task:      task,
		eventChan: eventChan,
		logger:    logger,
	}

	return worker, nil
}

func (w *Worker) ExecuteTask(ctx context.Context) (err error) {
	defer func() {
		r := recover()
		if r != nil {
			w.logger.Error(fmt.Sprintf("panic: %v", r))
			debug.PrintStack()
			//err = my_errors.NewErrorCode(api.CaseErrCode_CaseErrCode_SystemErr.String(), fmt.Sprintf("panic: %v", r))
		}
	}()

	execCtx, execCancel := context.WithCancel(ctx)
	w.execCancel = execCancel
	defer w.execCancel()

	w.logger.Info("init task")
	if err = w.init(execCtx); err != nil { //直接返回
		return fmt.Errorf("execute task init error info:%w", err)
	}

	w.logger.Info(fmt.Sprintf("execute task start"))
	if err = w.pipeline(execCtx); err != nil {
		return fmt.Errorf("execute task pipeline error info:%w", err)
	}

	//w.logger.Info("check task result files", slog.Int("count", len(w.ExpectedResults)))
	if err := w.checkTaskResultFiles(ctx); err != nil {
		return fmt.Errorf("execute task check task_result error info:%w", err)
	}

	return nil
}

func (w *Worker) pipeline(ctx context.Context) error {
	// w.reportTaskEvent(api.TaskEventRequest_TASK_STARTED, "")
	taskExecuteType := cmconfig.Global().GetString(constant.CfgTaskExecuteType)

	switch taskExecuteType {
	case "sdk":
		if err := w.pipelineSDK(ctx); err != nil { //直接返回
			return fmt.Errorf("[sdk]: %w", err)
		}
	case "shell":
		if err := w.pipelineShell(ctx); err != nil { //直接返回
			return fmt.Errorf("[shell]: %w", err)
		}
	default:
		return fmt.Errorf("unsupport task execute type!")
	}
	return nil
}

func (w *Worker) Cancel(ctx context.Context) {

	if w.execCancel == nil {
		w.logger.Warn("exec cancel is nil")
	}

	w.logger.Warn("cancel task")
	w.execCancel()
}

func (w *Worker) init(ctx context.Context) (err error) {

	return nil
}

// 产物检查
func (w *Worker) checkTaskResultFiles(ctx context.Context) (err error) {

	return nil
}
