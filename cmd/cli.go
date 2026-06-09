package cmd

import (
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"cron-scheduler_zzl/internal/command"
	"cron-scheduler_zzl/internal/query"
)

type CLI struct {
	taskCmd   *command.TaskCommand
	taskQuery *query.TaskQuery
}

func NewCLI(taskCmd *command.TaskCommand, taskQuery *query.TaskQuery) *CLI {
	return &CLI{taskCmd: taskCmd, taskQuery: taskQuery}
}

func (c *CLI) Run(args []string) {
	if len(args) < 1 {
		c.printHelp()
		return
	}

	switch args[0] {
	case "task":
		c.handleTask(args[1:])
	case "exec":
		c.handleExec(args[1:])
	case "stats":
		c.handleStats()
	case "group":
		c.handleGroup(args[1:])
	case "help":
		c.printHelp()
	default:
		fmt.Printf("未知命令: %s\n", args[0])
		c.printHelp()
	}
}

func (c *CLI) handleTask(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: task <create|list|get|pause|resume|delete|trigger>")
		return
	}

	switch args[0] {
	case "create":
		c.createTask(args[1:])
	case "list":
		c.listTasks(args[1:])
	case "get":
		c.getTask(args[1:])
	case "pause":
		c.pauseTask(args[1:])
	case "resume":
		c.resumeTask(args[1:])
	case "delete":
		c.deleteTask(args[1:])
	case "trigger":
		c.triggerTask(args[1:])
	default:
		fmt.Printf("未知子命令: task %s\n", args[0])
	}
}

func (c *CLI) createTask(args []string) {
	if len(args) < 3 {
		fmt.Println("用法: task create <名称> <cron表达式> <命令> [描述] [分组] [标签]")
		fmt.Println("示例: task create backup \"0 2 * * *\" \"./backup.sh\" \"每日备份\" \"system\" \"backup\"")
		return
	}

	name := args[0]
	cronExpr := args[1]
	command := args[2]
	description := ""
	group := "default"
	tags := ""

	if len(args) > 3 {
		description = args[3]
	}
	if len(args) > 4 {
		group = args[4]
	}
	if len(args) > 5 {
		tags = args[5]
	}

	task, err := c.taskCmd.CreateTask(name, description, cronExpr, command, "", group, tags, 300, 3, 30)
	if err != nil {
		fmt.Printf("创建任务失败: %v\n", err)
		return
	}

	fmt.Printf("任务创建成功: ID=%d, 名称=%s\n", task.ID, task.Name)
}

func (c *CLI) listTasks(args []string) {
	page := 1
	pageSize := 20

	if len(args) > 0 {
		if p, err := strconv.Atoi(args[0]); err == nil {
			page = p
		}
	}

	tasks, total, err := c.taskQuery.ListTasks(page, pageSize)
	if err != nil {
		fmt.Printf("获取任务列表失败: %v\n", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("没有任务")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\tCron表达式\t状态\t分组\t上次结果\t上次执行")
	for _, t := range tasks {
		lastRun := "-"
		if t.LastRunAt != nil {
			lastRun = t.LastRunAt.Format("2006-01-02 15:04:05")
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID, t.Name, t.CronExpr, t.Status, t.Group, t.LastResult, lastRun)
	}
	w.Flush()

	fmt.Printf("\n共 %d 个任务 (第 %d 页)\n", total, page)
}

func (c *CLI) getTask(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: task get <ID>")
		return
	}

	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		fmt.Printf("无效的ID: %s\n", args[0])
		return
	}

	task, err := c.taskQuery.GetTask(id)
	if err != nil || task == nil {
		fmt.Println("任务不存在")
		return
	}

	fmt.Printf("ID:       %d\n", task.ID)
	fmt.Printf("名称:     %s\n", task.Name)
	fmt.Printf("描述:     %s\n", task.Description)
	fmt.Printf("Cron:     %s\n", task.CronExpr)
	fmt.Printf("命令:     %s\n", task.Command)
	fmt.Printf("参数:     %s\n", task.Args)
	fmt.Printf("超时:     %d秒\n", task.Timeout)
	fmt.Printf("重试:     %d次 (间隔%d秒)\n", task.Retries, task.RetryDelay)
	fmt.Printf("状态:     %s\n", task.Status)
	fmt.Printf("分组:     %s\n", task.Group)
	fmt.Printf("标签:     %s\n", task.Tags)
	fmt.Printf("上次结果: %s\n", task.LastResult)
	if task.LastRunAt != nil {
		fmt.Printf("上次执行: %s\n", task.LastRunAt.Format("2006-01-02 15:04:05"))
	}
	if task.NextRunAt != nil {
		fmt.Printf("下次执行: %s\n", task.NextRunAt.Format("2006-01-02 15:04:05"))
	}
}

func (c *CLI) pauseTask(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: task pause <ID>")
		return
	}

	id, _ := strconv.ParseInt(args[0], 10, 64)
	if err := c.taskCmd.PauseTask(id); err != nil {
		fmt.Printf("暂停任务失败: %v\n", err)
		return
	}
	fmt.Println("任务已暂停")
}

func (c *CLI) resumeTask(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: task resume <ID>")
		return
	}

	id, _ := strconv.ParseInt(args[0], 10, 64)
	if err := c.taskCmd.ResumeTask(id); err != nil {
		fmt.Printf("恢复任务失败: %v\n", err)
		return
	}
	fmt.Println("任务已恢复")
}

func (c *CLI) deleteTask(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: task delete <ID>")
		return
	}

	id, _ := strconv.ParseInt(args[0], 10, 64)
	if err := c.taskCmd.DeleteTask(id); err != nil {
		fmt.Printf("删除任务失败: %v\n", err)
		return
	}
	fmt.Println("任务已删除")
}

func (c *CLI) triggerTask(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: task trigger <ID>")
		return
	}

	id, _ := strconv.ParseInt(args[0], 10, 64)
	exec, err := c.taskCmd.TriggerTask(id)
	if err != nil {
		fmt.Printf("触发任务失败: %v\n", err)
		return
	}
	fmt.Printf("任务已触发，执行ID: %d\n", exec.ID)
}

func (c *CLI) handleExec(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: exec <list|get|cancel>")
		return
	}

	switch args[0] {
	case "list":
		c.listExecutions(args[1:])
	case "get":
		c.getExecution(args[1:])
	case "cancel":
		c.cancelExecution(args[1:])
	default:
		fmt.Printf("未知子命令: exec %s\n", args[0])
	}
}

func (c *CLI) listExecutions(args []string) {
	page := 1
	pageSize := 20

	if len(args) > 0 {
		if p, err := strconv.Atoi(args[0]); err == nil {
			page = p
		}
	}

	executions, total, err := c.taskQuery.ListAllExecutions(page, pageSize)
	if err != nil {
		fmt.Printf("获取执行列表失败: %v\n", err)
		return
	}

	if len(executions) == 0 {
		fmt.Println("没有执行记录")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t任务名称\t状态\t耗时(秒)\t创建时间")
	for _, e := range executions {
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\n",
			e.ID, e.TaskName, e.Status, e.Duration, e.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	w.Flush()

	fmt.Printf("\n共 %d 条执行记录 (第 %d 页)\n", total, page)
}

func (c *CLI) getExecution(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: exec get <ID>")
		return
	}

	id, _ := strconv.ParseInt(args[0], 10, 64)
	exec, err := c.taskQuery.GetExecution(id)
	if err != nil || exec == nil {
		fmt.Println("执行记录不存在")
		return
	}

	fmt.Printf("ID:       %d\n", exec.ID)
	fmt.Printf("任务:     %s (ID=%d)\n", exec.TaskName, exec.TaskID)
	fmt.Printf("状态:     %s\n", exec.Status)
	fmt.Printf("重试次数: %d\n", exec.RetryCount)
	fmt.Printf("耗时:     %d秒\n", exec.Duration)
	if exec.ExitCode != 0 {
		fmt.Printf("退出码:   %d\n", exec.ExitCode)
	}
	if exec.Output != "" {
		fmt.Printf("输出:\n%s\n", exec.Output)
	}
	if exec.Error != "" {
		fmt.Printf("错误:\n%s\n", exec.Error)
	}
}

func (c *CLI) cancelExecution(args []string) {
	if len(args) < 1 {
		fmt.Println("用法: exec cancel <ID>")
		return
	}

	id, _ := strconv.ParseInt(args[0], 10, 64)
	if err := c.taskCmd.CancelExecution(id); err != nil {
		fmt.Printf("取消执行失败: %v\n", err)
		return
	}
	fmt.Println("执行已取消")
}

func (c *CLI) handleStats() {
	stats, err := c.taskQuery.GetDashboardStats()
	if err != nil {
		fmt.Printf("获取统计失败: %v\n", err)
		return
	}

	fmt.Println("=== 调度器统计 ===")
	fmt.Printf("总任务数:   %d\n", stats.TotalTasks)
	fmt.Printf("活跃任务:   %d\n", stats.ActiveTasks)
	fmt.Printf("暂停任务:   %d\n", stats.PausedTasks)
	fmt.Printf("总执行次数: %d\n", stats.TotalExecutions)
	fmt.Printf("成功次数:   %d\n", stats.SuccessCount)
	fmt.Printf("失败次数:   %d\n", stats.FailedCount)
	fmt.Printf("运行中:     %d\n", stats.RunningCount)
	fmt.Printf("成功率:     %.1f%%\n", stats.SuccessRate)
	fmt.Printf("平均耗时:   %.1f秒\n", stats.AvgDuration)

	if len(stats.RecentFailures) > 0 {
		fmt.Println("\n最近失败:")
		for _, e := range stats.RecentFailures {
			fmt.Printf("  - %s (ID=%d): %s\n", e.TaskName, e.ID, e.Error)
		}
	}
}

func (c *CLI) handleGroup(args []string) {
	if len(args) < 1 {
		groups, err := c.taskQuery.GetGroups()
		if err != nil {
			fmt.Printf("获取分组失败: %v\n", err)
			return
		}

		if len(groups) == 0 {
			fmt.Println("没有分组")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "分组\t任务数")
		for _, g := range groups {
			fmt.Fprintf(w, "%s\t%d\n", g.Name, g.TaskCount)
		}
		w.Flush()
		return
	}

	groupName := args[0]
	tasks, err := c.taskQuery.ListTasksByGroup(groupName)
	if err != nil {
		fmt.Printf("获取分组任务失败: %v\n", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Printf("分组 %s 没有任务\n", groupName)
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\tCron表达式\t状态")
	for _, t := range tasks {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", t.ID, t.Name, t.CronExpr, t.Status)
	}
	w.Flush()
}

func (c *CLI) printHelp() {
	fmt.Println("Cron Scheduler - 定时任务调度器")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  task create <名称> <cron> <命令> [描述] [分组] [标签]  创建任务")
	fmt.Println("  task list [页码]                                        列出任务")
	fmt.Println("  task get <ID>                                           查看任务详情")
	fmt.Println("  task pause <ID>                                         暂停任务")
	fmt.Println("  task resume <ID>                                        恢复任务")
	fmt.Println("  task delete <ID>                                        删除任务")
	fmt.Println("  task trigger <ID>                                       手动触发")
	fmt.Println("  exec list [页码]                                        列出执行记录")
	fmt.Println("  exec get <ID>                                           查看执行详情")
	fmt.Println("  exec cancel <ID>                                        取消执行")
	fmt.Println("  stats                                                   查看统计")
	fmt.Println("  group [分组名]                                          查看分组")
	fmt.Println("  help                                                    显示帮助")
}
