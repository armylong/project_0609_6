package template

import (
	"fmt"
	"strings"
	"time"
)

type TaskTemplate struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CronExpr    string `json:"cron_expr"`
	Command     string `json:"command"`
	Args        string `json:"args"`
	Timeout     int    `json:"timeout"`
	Retries     int    `json:"retries"`
	RetryDelay  int    `json:"retry_delay"`
	Group       string `json:"group"`
	Tags        string `json:"tags"`
}

var builtinTemplates = []*TaskTemplate{
	{
		Name:        "系统健康检查",
		Description: "定期检查系统服务是否正常运行",
		CronExpr:    "*/5 * * * *",
		Command:     "curl",
		Args:        "-s -o /dev/null -w '%{http_code}' http://localhost:8080/api/v1/dashboard/health",
		Timeout:     30,
		Retries:     2,
		RetryDelay:  10,
		Group:       "system",
		Tags:        "health,monitor",
	},
	{
		Name:        "日志清理",
		Description: "定期清理过期的日志和执行记录",
		CronExpr:    "0 2 * * *",
		Command:     "echo",
		Args:        "清理30天前的日志",
		Timeout:     300,
		Retries:     1,
		RetryDelay:  60,
		Group:       "maintenance",
		Tags:        "cleanup,log",
	},
	{
		Name:        "数据库备份",
		Description: "定期备份数据库",
		CronExpr:    "0 3 * * *",
		Command:     "echo",
		Args:        "执行数据库备份",
		Timeout:     600,
		Retries:     3,
		RetryDelay:  30,
		Group:       "maintenance",
		Tags:        "backup,database",
	},
	{
		Name:        "磁盘空间检查",
		Description: "检查磁盘空间使用情况",
		CronExpr:    "0 */6 * * *",
		Command:     "df",
		Args:        "-h",
		Timeout:     10,
		Retries:     1,
		RetryDelay:  5,
		Group:       "system",
		Tags:        "disk,monitor",
	},
	{
		Name:        "SSL证书检查",
		Description: "检查SSL证书是否即将过期",
		CronExpr:    "0 8 * * 1",
		Command:     "echo",
		Args:        "检查SSL证书",
		Timeout:     60,
		Retries:     2,
		RetryDelay:  10,
		Group:       "security",
		Tags:        "ssl,security",
	},
	{
		Name:        "内存监控",
		Description: "监控系统内存使用情况",
		CronExpr:    "*/10 * * * *",
		Command:     "free",
		Args:        "-m",
		Timeout:     10,
		Retries:     1,
		RetryDelay:  5,
		Group:       "system",
		Tags:        "memory,monitor",
	},
}

func GetBuiltinTemplates() []*TaskTemplate {
	return builtinTemplates
}

func GetTemplateByName(name string) *TaskTemplate {
	for _, t := range builtinTemplates {
		if t.Name == name {
			return t
		}
	}
	return nil
}

func GetTemplatesByGroup(group string) []*TaskTemplate {
	var result []*TaskTemplate
	for _, t := range builtinTemplates {
		if t.Group == group {
			result = append(result, t)
		}
	}
	return result
}

func GetTemplatesByTag(tag string) []*TaskTemplate {
	var result []*TaskTemplate
	for _, t := range builtinTemplates {
		tags := strings.Split(t.Tags, ",")
		for _, tg := range tags {
			if strings.TrimSpace(tg) == tag {
				result = append(result, t)
				break
			}
		}
	}
	return result
}

func RenderTemplate(tmpl *TaskTemplate, vars map[string]string) *TaskTemplate {
	result := *tmpl

	result.Command = replaceVars(result.Command, vars)
	result.Args = replaceVars(result.Args, vars)
	result.Group = replaceVars(result.Group, vars)

	if result.Timeout == 0 {
		result.Timeout = 300
	}
	if result.Retries == 0 {
		result.Retries = 3
	}
	if result.RetryDelay == 0 {
		result.RetryDelay = 30
	}

	return &result
}

func replaceVars(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, fmt.Sprintf("{{%s}}", k), v)
	}
	s = strings.ReplaceAll(s, "{{date}}", time.Now().Format("2006-01-02"))
	s = strings.ReplaceAll(s, "{{time}}", time.Now().Format("15:04:05"))
	s = strings.ReplaceAll(s, "{{datetime}}", time.Now().Format("2006-01-02_15:04:05"))
	return s
}
