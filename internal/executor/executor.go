package executor

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type Executor struct {
	store *store.Store
}

func NewExecutor(store *store.Store) *Executor {
	return &Executor{store: store}
}

func (e *Executor) Execute(ctx context.Context, task *model.Task) *model.Execution {
	execRecord := model.NewExecution(task.ID, task.Name)
	execRecord.MarkRunning()

	id, _ := e.store.SaveExecution(execRecord)
	execRecord.ID = id

	now := time.Now()
	task.LastRunAt = &now
	task.LastResult = "running"
	e.store.UpdateTask(task)

	var lastErr error
	for attempt := 0; attempt <= task.Retries; attempt++ {
		if attempt > 0 {
			execRecord.RetryCount = attempt
			e.store.SaveTaskLog(model.NewTaskLog(task.ID, task.Name, "info",
				fmt.Sprintf("第%d次重试", attempt)))
			time.Sleep(time.Duration(task.RetryDelay) * time.Second)
		}

		output, err := e.runCommand(ctx, task.Command, task.Args, task.Timeout)
		if err == nil {
			execRecord.MarkSuccess(output)
			e.store.UpdateExecution(execRecord)

			task.LastResult = "success"
			e.store.UpdateTask(task)

			e.store.SaveTaskLog(model.NewTaskLog(task.ID, task.Name, "info", "执行成功"))
			return execRecord
		}

		lastErr = err
		if ctx.Err() == context.DeadlineExceeded {
			execRecord.MarkTimeout()
			e.store.UpdateExecution(execRecord)

			task.LastResult = "timeout"
			e.store.UpdateTask(task)

			e.store.SaveTaskLog(model.NewTaskLog(task.ID, task.Name, "error", "执行超时"))
			e.sendNotification(task, "timeout", "任务执行超时",
				fmt.Sprintf("任务 %s 执行超时（%d秒）", task.Name, task.Timeout))
			return execRecord
		}
	}

	execRecord.MarkFailed(lastErr.Error(), 1)
	e.store.UpdateExecution(execRecord)

	task.LastResult = "failed"
	e.store.UpdateTask(task)

	e.store.SaveTaskLog(model.NewTaskLog(task.ID, task.Name, "error",
		fmt.Sprintf("执行失败: %s", lastErr.Error())))
	e.sendNotification(task, "failure", "任务执行失败",
		fmt.Sprintf("任务 %s 执行失败（重试%d次）: %s", task.Name, task.Retries, lastErr.Error()))

	return execRecord
}

func (e *Executor) runCommand(ctx context.Context, command, args string, timeout int) (string, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if args != "" {
		argParts := strings.Fields(args)
		cmd = exec.CommandContext(timeoutCtx, command, argParts...)
	} else {
		cmd = exec.CommandContext(timeoutCtx, "sh", "-c", command)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := stderr.String()
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("%s", errMsg)
	}

	return stdout.String(), nil
}

func (e *Executor) sendNotification(task *model.Task, nType, title, content string) {
	n := model.NewNotification(task.ID, task.Name, nType, title, content)
	e.store.SaveNotification(n)
}
