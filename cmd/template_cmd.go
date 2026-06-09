package cmd

import (
	"fmt"
	"os"

	"cron-scheduler_zzl/internal/template"
)

func runTemplateList() {
	templates := template.GetBuiltinTemplates()

	fmt.Fprintf(os.Stderr, "\n可用的任务模板:\n")
	fmt.Fprintf(os.Stderr, "%-20s %-15s %-30s %s\n", "名称", "分组", "描述", "Cron表达式")
	fmt.Fprintf(os.Stderr, "%-20s %-15s %-30s %s\n", "──────", "────", "──────", "──────────")

	for _, t := range templates {
		fmt.Fprintf(os.Stderr, "%-20s %-15s %-30s %s\n", t.Name, t.Group, t.Description, t.CronExpr)
	}
}

func runTemplateShow(name string) {
	tmpl := template.GetTemplateByName(name)
	if tmpl == nil {
		fmt.Fprintf(os.Stderr, "模板 %q 不存在\n", name)
		return
	}

	fmt.Fprintf(os.Stderr, "\n模板详情:\n")
	fmt.Fprintf(os.Stderr, "  名称:       %s\n", tmpl.Name)
	fmt.Fprintf(os.Stderr, "  描述:       %s\n", tmpl.Description)
	fmt.Fprintf(os.Stderr, "  Cron表达式: %s\n", tmpl.CronExpr)
	fmt.Fprintf(os.Stderr, "  命令:       %s\n", tmpl.Command)
	fmt.Fprintf(os.Stderr, "  参数:       %s\n", tmpl.Args)
	fmt.Fprintf(os.Stderr, "  超时:       %ds\n", tmpl.Timeout)
	fmt.Fprintf(os.Stderr, "  重试次数:   %d\n", tmpl.Retries)
	fmt.Fprintf(os.Stderr, "  重试延迟:   %ds\n", tmpl.RetryDelay)
	fmt.Fprintf(os.Stderr, "  分组:       %s\n", tmpl.Group)
	fmt.Fprintf(os.Stderr, "  标签:       %s\n", tmpl.Tags)
}
