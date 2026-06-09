package command

import (
	"errors"
	"fmt"

	"cron-scheduler_zzl/internal/model"
	"cron-scheduler_zzl/internal/store"
)

type TaskCommand struct {
	store *store.Store
}

func NewTaskCommand(store *store.Store) *TaskCommand {
	return &TaskCommand{store: store}
}

func (c *TaskCommand) CreateTask(name, description, cronExpr, command, args, group, tags string, timeout, retries, retryDelay int) (*model.Task, error) {
	if name == "" {
		return nil, errors.New("任务名称不能为空")
	}
	if cronExpr == "" {
		return nil, errors.New("Cron表达式不能为空")
	}
	if command == "" {
		return nil, errors.New("执行命令不能为空")
	}

	existing, _ := c.store.FindTaskByName(name)
	if existing != nil {
		return nil, fmt.Errorf("任务名称已存在: %s", name)
	}

	task := model.NewTask(name, cronExpr, command)
	task.Description = description
	task.Args = args
	task.Group = group
	task.Tags = tags
	if timeout > 0 {
		task.Timeout = timeout
	}
	if retries >= 0 {
		task.Retries = retries
	}
	if retryDelay > 0 {
		task.RetryDelay = retryDelay
	}

	id, err := c.store.SaveTask(task)
	if err != nil {
		return nil, err
	}
	task.ID = id

	c.store.SaveTaskLog(model.NewTaskLog(id, name, "info", "任务创建"))

	return task, nil
}

func (c *TaskCommand) UpdateTask(id int64, name, description, cronExpr, command, args, group, tags string, timeout, retries, retryDelay int) (*model.Task, error) {
	task, err := c.store.FindTaskByID(id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("任务不存在")
	}

	if name != "" {
		task.Name = name
	}
	if description != "" {
		task.Description = description
	}
	if cronExpr != "" {
		task.CronExpr = cronExpr
	}
	if command != "" {
		task.Command = command
	}
	if args != "" {
		task.Args = args
	}
	if group != "" {
		task.Group = group
	}
	if tags != "" {
		task.Tags = tags
	}
	if timeout > 0 {
		task.Timeout = timeout
	}
	if retries >= 0 {
		task.Retries = retries
	}
	if retryDelay > 0 {
		task.RetryDelay = retryDelay
	}

	if err := c.store.UpdateTask(task); err != nil {
		return nil, err
	}

	c.store.SaveTaskLog(model.NewTaskLog(id, task.Name, "info", "任务更新"))

	return task, nil
}

func (c *TaskCommand) DeleteTask(id int64) error {
	task, err := c.store.FindTaskByID(id)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("任务不存在")
	}

	c.store.SaveTaskLog(model.NewTaskLog(id, task.Name, "info", "任务删除"))

	return c.store.DeleteTask(id)
}

func (c *TaskCommand) PauseTask(id int64) error {
	task, err := c.store.FindTaskByID(id)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("任务不存在")
	}
	if task.Status == model.TaskStatusPaused {
		return errors.New("任务已暂停")
	}

	task.Pause()
	if err := c.store.UpdateTask(task); err != nil {
		return err
	}

	c.store.SaveTaskLog(model.NewTaskLog(id, task.Name, "info", "任务暂停"))
	return nil
}

func (c *TaskCommand) ResumeTask(id int64) error {
	task, err := c.store.FindTaskByID(id)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("任务不存在")
	}
	if task.Status == model.TaskStatusActive {
		return errors.New("任务已在运行")
	}

	task.Resume()
	if err := c.store.UpdateTask(task); err != nil {
		return err
	}

	c.store.SaveTaskLog(model.NewTaskLog(id, task.Name, "info", "任务恢复"))
	return nil
}

func (c *TaskCommand) DisableTask(id int64) error {
	task, err := c.store.FindTaskByID(id)
	if err != nil {
		return err
	}
	if task == nil {
		return errors.New("任务不存在")
	}

	task.Disable()
	if err := c.store.UpdateTask(task); err != nil {
		return err
	}

	c.store.SaveTaskLog(model.NewTaskLog(id, task.Name, "info", "任务禁用"))
	return nil
}

func (c *TaskCommand) TriggerTask(id int64) (*model.Execution, error) {
	task, err := c.store.FindTaskByID(id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("任务不存在")
	}

	exec := model.NewExecution(task.ID, task.Name)
	execID, err := c.store.SaveExecution(exec)
	if err != nil {
		return nil, err
	}
	exec.ID = execID

	c.store.SaveTaskLog(model.NewTaskLog(task.ID, task.Name, "info", "手动触发执行"))

	return exec, nil
}

func (c *TaskCommand) CancelExecution(id int64) error {
	exec, err := c.store.FindExecutionByID(id)
	if err != nil {
		return err
	}
	if exec == nil {
		return errors.New("执行记录不存在")
	}
	if exec.IsFinished() {
		return errors.New("执行已完成，无法取消")
	}

	exec.Status = model.ExecutionStatusCancelled
	if err := c.store.UpdateExecution(exec); err != nil {
		return err
	}

	c.store.SaveTaskLog(model.NewTaskLog(exec.TaskID, exec.TaskName, "info", "执行取消"))
	return nil
}

func (c *TaskCommand) CleanOldExecutions(days int) (int64, error) {
	if days <= 0 {
		return 0, errors.New("天数必须大于0")
	}
	return c.store.CleanOldExecutions(days)
}

func (c *TaskCommand) MarkNotificationRead(id int64) error {
	return c.store.MarkNotificationRead(id)
}

func (c *TaskCommand) BatchPause(ids []int64) (int64, error) {
	var count int64
	for _, id := range ids {
		if err := c.PauseTask(id); err == nil {
			count++
		}
	}
	return count, nil
}

func (c *TaskCommand) BatchResume(ids []int64) (int64, error) {
	var count int64
	for _, id := range ids {
		if err := c.ResumeTask(id); err == nil {
			count++
		}
	}
	return count, nil
}

func (c *TaskCommand) BatchDelete(ids []int64) (int64, error) {
	var count int64
	for _, id := range ids {
		if err := c.DeleteTask(id); err == nil {
			count++
		}
	}
	return count, nil
}
