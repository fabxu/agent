package worker

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"syscall"
)

func execCommand(ctx context.Context, workDir, command string, args []string) error {
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = workDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	err := cmd.Run()

	if err != nil {
		slog.Warn("execCommand Run", "command:", command, "err:", err.Error())
		// 检查错误是否是由于进程被杀死
		exitError, ok := err.(*exec.ExitError)
		if !ok {
			return fmt.Errorf("script internal get exist error fail:%v ", err.Error())
		}
		// 获取退出状态
		status := exitError.Sys().(syscall.WaitStatus)
		// 检查是否由于进程被杀死
		if status.Signaled() && status.Signal() == syscall.SIGKILL {
			return fmt.Errorf("task be killed by actively")
		}
		return fmt.Errorf("script internal fail:%v ", err.Error())
	}
	return nil
}
