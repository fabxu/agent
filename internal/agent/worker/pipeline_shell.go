package worker

import (
	"context"
	"fmt"
)

//runBash = `#!/bin/bash
//set -e
//source activate pillar
//
//mkdir -p tmp output
//
//exec python3 -u -m autolabel $TASK_CONFIG \
//	--case-path $TASK_META \
//	--server LocalProcess \
//	--record record.log \
//	--env-name pillar \
//	--loader-configfile $TASK_LOAD_FILE \
//	--server-configfile $TASK_SERVER_FILE \
//	--out-dir output \
//	--temp-dir tmp
//	`

var (
	// 任务启动命令，通过bash启动
	runBash = `#!/bin/bash

	echo test
    sleep 10
	`
)

func (w *Worker) pipelineShell(ctx context.Context) error {
	w.logger.Info("start execute task")
	command := "bash"
	args := []string{"-c", runBash}

	if err := execCommand(ctx, w.WorkDir, command, args); err != nil {
		return fmt.Errorf("do exec command error:%w", err)
	}
	return nil
}
