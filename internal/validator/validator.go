package validator

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationResult struct {
	Valid   bool            `json:"valid"`
	Errors  []ValidationError `json:"errors,omitempty"`
}

func ValidateTaskCreate(name, cronExpr, command, group string, timeout, retries int) *ValidationResult {
	var errors []ValidationError

	if strings.TrimSpace(name) == "" {
		errors = append(errors, ValidationError{Field: "name", Message: "任务名称不能为空"})
	} else if len(name) > 128 {
		errors = append(errors, ValidationError{Field: "name", Message: "任务名称不能超过128个字符"})
	} else if !isValidName(name) {
		errors = append(errors, ValidationError{Field: "name", Message: "任务名称只能包含字母、数字、下划线和中划线"})
	}

	if strings.TrimSpace(cronExpr) == "" {
		errors = append(errors, ValidationError{Field: "cron_expr", Message: "Cron表达式不能为空"})
	} else if !isValidCronExpr(cronExpr) {
		errors = append(errors, ValidationError{Field: "cron_expr", Message: "无效的Cron表达式"})
	}

	if strings.TrimSpace(command) == "" {
		errors = append(errors, ValidationError{Field: "command", Message: "执行命令不能为空"})
	} else if len(command) > 2048 {
		errors = append(errors, ValidationError{Field: "command", Message: "命令长度不能超过2048个字符"})
	}

	if group != "" && len(group) > 64 {
		errors = append(errors, ValidationError{Field: "group", Message: "分组名称不能超过64个字符"})
	}

	if timeout < 0 {
		errors = append(errors, ValidationError{Field: "timeout", Message: "超时时间不能为负数"})
	} else if timeout > 86400 {
		errors = append(errors, ValidationError{Field: "timeout", Message: "超时时间不能超过86400秒(24小时)"})
	}

	if retries < 0 {
		errors = append(errors, ValidationError{Field: "retries", Message: "重试次数不能为负数"})
	} else if retries > 100 {
		errors = append(errors, ValidationError{Field: "retries", Message: "重试次数不能超过100次"})
	}

	return &ValidationResult{
		Valid:  len(errors) == 0,
		Errors: errors,
	}
}

func ValidateTaskUpdate(name, cronExpr, command, group string, timeout, retries int) *ValidationResult {
	var errors []ValidationError

	if name != "" {
		if len(name) > 128 {
			errors = append(errors, ValidationError{Field: "name", Message: "任务名称不能超过128个字符"})
		} else if !isValidName(name) {
			errors = append(errors, ValidationError{Field: "name", Message: "任务名称只能包含字母、数字、下划线和中划线"})
		}
	}

	if cronExpr != "" && !isValidCronExpr(cronExpr) {
		errors = append(errors, ValidationError{Field: "cron_expr", Message: "无效的Cron表达式"})
	}

	if command != "" && len(command) > 2048 {
		errors = append(errors, ValidationError{Field: "command", Message: "命令长度不能超过2048个字符"})
	}

	if group != "" && len(group) > 64 {
		errors = append(errors, ValidationError{Field: "group", Message: "分组名称不能超过64个字符"})
	}

	if timeout != 0 {
		if timeout < 0 {
			errors = append(errors, ValidationError{Field: "timeout", Message: "超时时间不能为负数"})
		} else if timeout > 86400 {
			errors = append(errors, ValidationError{Field: "timeout", Message: "超时时间不能超过86400秒"})
		}
	}

	if retries < 0 {
		errors = append(errors, ValidationError{Field: "retries", Message: "重试次数不能为负数"})
	} else if retries > 100 {
		errors = append(errors, ValidationError{Field: "retries", Message: "重试次数不能超过100次"})
	}

	return &ValidationResult{
		Valid:  len(errors) == 0,
		Errors: errors,
	}
}

func isValidName(name string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\u4e00-\u9fa5]+$`, name)
	return matched
}

func isValidCronExpr(expr string) bool {
	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	_, err := parser.Parse(expr)
	if err != nil {
		parser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		_, err = parser.Parse(expr)
		return err == nil
	}
	return true
}

func GetNextRunTimes(cronExpr string, count int) ([]time.Time, error) {
	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	schedule, err := parser.Parse(cronExpr)
	if err != nil {
		parser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		schedule, err = parser.Parse(cronExpr)
		if err != nil {
			return nil, fmt.Errorf("无效的Cron表达式: %w", err)
		}
	}

	var times []time.Time
	now := time.Now()
	for i := 0; i < count; i++ {
		next := schedule.Next(now)
		times = append(times, next)
		now = next
	}

	return times, nil
}

func ValidateCronExpr(expr string) (string, error) {
	if !isValidCronExpr(expr) {
		return "", fmt.Errorf("无效的Cron表达式: %s", expr)
	}

	times, err := GetNextRunTimes(expr, 3)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Cron表达式有效，接下来3次执行时间:\n")
	for i, t := range times {
		result += fmt.Sprintf("  %d. %s\n", i+1, t.Format("2006-01-02 15:04:05"))
	}

	return result, nil
}

func SanitizeInput(input string) string {
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, "\x00", "")
	return input
}

func ValidatePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func ValidateDays(days int) (int, error) {
	if days <= 0 {
		return 0, fmt.Errorf("天数必须大于0")
	}
	if days > 365 {
		return 0, fmt.Errorf("天数不能超过365")
	}
	return days, nil
}
